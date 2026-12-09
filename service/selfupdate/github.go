package selfupdate

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
)

const (
	defaultRepo      = "cloudwebsite/new-api"
	defaultAPIBase   = "https://api.github.com"
	defaultUserAgent = "new-api-selfupdate"
)

var defaultAccelerators = []string{
	"https://gh-proxy.com",
	"https://ghfast.top",
	"https://ghproxy.net",
}

type ReleaseAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Size               int64  `json:"size"`
}

type Release struct {
	TagName    string         `json:"tag_name"`
	Name       string         `json:"name"`
	Body       string         `json:"body"`
	Draft      bool           `json:"draft"`
	Prerelease bool           `json:"prerelease"`
	PublishedAt string        `json:"published_at"`
	Assets     []ReleaseAsset `json:"assets"`
}

type ProgressFunc func(received, total int64)

func fetchReleases(ctx context.Context, apiBase, repo string) ([]Release, error) {
	if apiBase == "" {
		apiBase = defaultAPIBase
	}
	if repo == "" {
		repo = defaultRepo
	}
	url := strings.TrimRight(apiBase, "/") + "/repos/" + repo + "/releases?per_page=30"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", defaultUserAgent)
	if token := strings.TrimSpace(os.Getenv("GITHUB_TOKEN")); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	cli := &http.Client{Timeout: 30 * time.Second}
	resp, err := cli.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
		if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests {
		return nil, fmt.Errorf("release check rate limited")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("release check HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	var releases []Release
	if err := common.Unmarshal(body, &releases); err != nil {
		return nil, fmt.Errorf("unexpected release payload: %w", err)
	}
	return releases, nil
}

func selectLatestRelease(releases []Release, allowPrerelease bool) *Release {
	var latest *Release
	for i := range releases {
		r := &releases[i]
		if r.Draft || r.TagName == "" {
			continue
		}
		if r.Prerelease && !allowPrerelease {
			continue
		}
		if _, ok := parseSemver(r.TagName); !ok {
			continue
		}
		if latest == nil || CompareSemver(r.TagName, latest.TagName) > 0 {
			latest = r
		}
	}
	return latest
}

func findLinuxAmd64Asset(r *Release) *ReleaseAsset {
	if r == nil {
		return nil
	}
	wantExact := "new-api-" + NormalizeTag(r.TagName)
	var fallback *ReleaseAsset
	for i := range r.Assets {
		a := &r.Assets[i]
		name := strings.ToLower(a.Name)
		if a.Name == wantExact || name == strings.ToLower(wantExact) {
			return a
		}
		if strings.Contains(name, "arm") || strings.Contains(name, "darwin") || strings.Contains(name, "windows") || strings.HasSuffix(name, ".txt") || strings.HasSuffix(name, ".md") {
			continue
		}
		if strings.HasPrefix(name, "new-api-") && fallback == nil {
			fallback = a
		}
	}
	return fallback
}

func proxyDownloadURL(accel, original string) string {
	accel = strings.TrimRight(strings.TrimSpace(accel), "/")
	if accel == "" {
		return original
	}
	return accel + "/" + original
}

func downloadToFile(ctx context.Context, url, dest string, expectedSize int64, onProgress ProgressFunc) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", defaultUserAgent)
	cli := &http.Client{Timeout: 0}
	resp, err := cli.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download HTTP %d", resp.StatusCode)
	}
	total := expectedSize
	if resp.ContentLength > 0 {
		total = resp.ContentLength
	}
	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer f.Close()

	buf := make([]byte, 256<<10)
	var received int64
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, err := f.Write(buf[:n]); err != nil {
				return err
			}
			received += int64(n)
			if onProgress != nil {
				onProgress(received, total)
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return readErr
		}
	}
	if total > 0 && received != total {
		return fmt.Errorf("download size mismatch: got %d want %d", received, total)
	}
	return nil
}
