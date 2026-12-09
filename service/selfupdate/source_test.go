package selfupdate

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSourceConfigNormalizeDefaults(t *testing.T) {
	cfg := SourceConfig{}.Normalize()
	assert.Equal(t, SourceModeAuto, cfg.Mode)
	assert.Equal(t, "auto", cfg.Supervisor)
	require.NotEmpty(t, cfg.Accels)
	assert.Equal(t, defaultAccelerators[0], cfg.Accels[0])
}

func TestDownloadURLsByMode(t *testing.T) {
	original := "https://github.com/cloudwebsite/new-api/releases/download/v1.0.0/new-api-v1.0.0"
	accels := []string{"https://gh-proxy.com", "https://ghfast.top"}

	github := downloadURLs(SourceConfig{Mode: SourceModeGitHub, Accels: accels}, original)
	require.Equal(t, []string{original}, github)

	accel := downloadURLs(SourceConfig{Mode: SourceModeAccel, Accels: accels}, original)
	require.Equal(t, []string{
		"https://gh-proxy.com/" + original,
		"https://ghfast.top/" + original,
	}, accel)

	auto := downloadURLs(SourceConfig{Mode: SourceModeAuto, Accels: accels}, original)
	require.Equal(t, []string{
		original,
		"https://gh-proxy.com/" + original,
		"https://ghfast.top/" + original,
	}, auto)
}

func TestSourceConfigValidateRejectsBadMode(t *testing.T) {
	err := SourceConfig{Mode: "static"}.Validate()
	require.NoError(t, err) // Normalize maps unknown mode to auto
	assert.Equal(t, SourceModeAuto, SourceConfig{Mode: "static"}.Normalize().Mode)
}
