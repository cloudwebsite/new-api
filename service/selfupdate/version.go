package selfupdate

import (
	"regexp"
	"strconv"
	"strings"
)

var semverRE = regexp.MustCompile(`(?i)^v?(\d+)\.(\d+)\.(\d+)(?:-([0-9A-Za-z.-]+))?(?:\+.*)?$`)

type semver struct {
	major, minor, patch int
	pre                 string
}

func parseSemver(v string) (semver, bool) {
	m := semverRE.FindStringSubmatch(strings.TrimSpace(v))
	if m == nil {
		return semver{}, false
	}
	major, _ := strconv.Atoi(m[1])
	minor, _ := strconv.Atoi(m[2])
	patch, _ := strconv.Atoi(m[3])
	return semver{major: major, minor: minor, patch: patch, pre: m[4]}, true
}

// CompareSemver 返回 -1/0/1。非 semver 视为更小。
func CompareSemver(a, b string) int {
	sa, oka := parseSemver(a)
	sb, okb := parseSemver(b)
	if !oka && !okb {
		return 0
	}
	if !oka {
		return -1
	}
	if !okb {
		return 1
	}
	for _, pair := range [][2]int{{sa.major, sb.major}, {sa.minor, sb.minor}, {sa.patch, sb.patch}} {
		if pair[0] != pair[1] {
			if pair[0] < pair[1] {
				return -1
			}
			return 1
		}
	}
	if sa.pre == sb.pre {
		return 0
	}
	if sa.pre == "" {
		return 1
	}
	if sb.pre == "" {
		return -1
	}
	if sa.pre < sb.pre {
		return -1
	}
	return 1
}

func HasUpdate(latest, current string) bool {
	return CompareSemver(latest, current) > 0
}

func NormalizeTag(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return v
	}
	if !strings.HasPrefix(strings.ToLower(v), "v") {
		return "v" + v
	}
	return v
}

// prevVersionForTarget 仅在磁盘 to_version 与本次目标一致时返回 from_version。
// 否则返回空，避免上一跳（如 1.0.6→1.0.7）在升 1.0.8 时被当成起点。
func prevVersionForTarget(fromVer, diskTo, target string) string {
	if fromVer == "" {
		return ""
	}
	diskTo = NormalizeTag(diskTo)
	target = NormalizeTag(target)
	if target == "" || diskTo == "" || CompareSemver(diskTo, target) == 0 {
		return fromVer
	}
	return ""
}
