package common

import (
	"os"
	"path"
	"strings"
)

const (
	DefaultLoginPath     = "/sign-in"
	MaxLoginPathLength   = 64
	LoginPageMarkerScript = `<script>window.__NEW_API_LOGIN_PAGE__=true</script>`
)

// HomePageEnabled controls whether GET / and the home page content API stay open.
// Defaults to true to match the historical public landing page.
var HomePageEnabled = true

// LoginPath is the browser path that renders the sign-in form.
// Empty or DefaultLoginPath keeps the historical /sign-in behavior.
var LoginPath = DefaultLoginPath

// reservedLoginPathPrefixes cannot host the custom login page.
var reservedLoginPathPrefixes = []string{
	"/api",
	"/v1",
	"/pg",
	"/assets",
	"/setup",
	"/dashboard",
	"/sign-up",
	"/reset",
	"/otp",
	"/oauth",
}

// EffectiveLoginPath returns the active login page path after env override.
func EffectiveLoginPath() string {
	if envPath, ok := lookupLoginPathEnv(); ok {
		normalized, err := NormalizeLoginPath(envPath)
		if err == nil {
			return normalized
		}
	}
	normalized, err := NormalizeLoginPath(LoginPath)
	if err != nil {
		return DefaultLoginPath
	}
	return normalized
}

// IsDefaultLoginPath reports whether the effective login page is still /sign-in.
func IsDefaultLoginPath() bool {
	return EffectiveLoginPath() == DefaultLoginPath
}

// IsHomePagePath reports paths that should return 404 when the home page is off.
func IsHomePagePath(requestPath string) bool {
	cleaned := path.Clean("/" + strings.TrimSpace(requestPath))
	return cleaned == "/" || cleaned == "/index.html"
}

// MatchesLoginPath reports whether requestPath is exactly the configured login page.
func MatchesLoginPath(requestPath string) bool {
	cleaned := path.Clean("/" + strings.TrimSpace(requestPath))
	return cleaned == EffectiveLoginPath()
}

// NormalizeLoginPath validates and normalizes a login page path.
func NormalizeLoginPath(raw string) (string, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return DefaultLoginPath, nil
	}
	if strings.Contains(value, "\\") || strings.Contains(value, "..") {
		return "", NewMessage("Login path cannot contain .. or backslashes")
	}
	if !strings.HasPrefix(value, "/") {
		return "", NewMessage("Login path must start with /")
	}
	if len(value) > MaxLoginPathLength {
		return "", NewMessage("Login path must be at most {{max}} characters", map[string]any{"max": MaxLoginPathLength})
	}
	cleaned := path.Clean(value)
	if cleaned == "/" || cleaned == "." {
		return "", NewMessage("Login path cannot be the site root")
	}
	if cleaned != value {
		// Reject inputs that only become valid after Clean (for example /a//b).
		return "", NewMessage("Login path is invalid")
	}
	for _, reserved := range reservedLoginPathPrefixes {
		if cleaned == reserved || strings.HasPrefix(cleaned, reserved+"/") {
			return "", NewMessage("Login path cannot use reserved prefix {{prefix}}", map[string]any{"prefix": reserved})
		}
	}
	segments := strings.Split(strings.Trim(cleaned, "/"), "/")
	for _, segment := range segments {
		if segment == "" {
			return "", NewMessage("Login path is invalid")
		}
		for _, r := range segment {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
				continue
			}
			return "", NewMessage("Login path may only contain letters, digits, hyphen, and underscore")
		}
	}
	return cleaned, nil
}

// InjectLoginPageMarker inserts the login-page boolean marker into index HTML.
// The marker never repeats the login path.
func InjectLoginPageMarker(indexHTML []byte) []byte {
	html := string(indexHTML)
	if strings.Contains(html, "__NEW_API_LOGIN_PAGE__") {
		return indexHTML
	}
	if idx := strings.Index(strings.ToLower(html), "</head>"); idx >= 0 {
		return []byte(html[:idx] + LoginPageMarkerScript + html[idx:])
	}
	return append(indexHTML, []byte(LoginPageMarkerScript)...)
}

func lookupLoginPathEnv() (string, bool) {
	value, ok := os.LookupEnv("LOGIN_PATH")
	if !ok {
		return "", false
	}
	return strings.TrimSpace(value), true
}

// ValidateLoginPathOption rejects illegal LoginPath option values before persistence.
func ValidateLoginPathOption(value string) error {
	_, err := NormalizeLoginPath(value)
	if err != nil {
		return err
	}
	return nil
}
