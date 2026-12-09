package selfupdate

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCompareSemver(t *testing.T) {
	assert.Equal(t, -1, CompareSemver("v1.0.0", "v1.0.1"))
	assert.Equal(t, 1, CompareSemver("v1.2.0", "v1.1.9"))
	assert.Equal(t, 0, CompareSemver("v1.2.3", "1.2.3"))
	assert.True(t, HasUpdate("v2.0.0", "v1.9.9"))
	assert.False(t, HasUpdate("v1.0.0", "v1.0.0"))
	assert.False(t, HasUpdate("v1.0.0", "v1.0.1"))
	assert.Equal(t, "v1.2.3", NormalizeTag("1.2.3"))
}

func TestSelectLatestReleasePicksHighestSemver(t *testing.T) {
	releases := []Release{
		{TagName: "v1.0.0", Draft: false, Prerelease: false},
		{TagName: "v1.0.1", Draft: false, Prerelease: false},
		{TagName: "v0.9.9", Draft: false, Prerelease: false},
		{TagName: "v2.0.0", Draft: true, Prerelease: false},
	}
	latest := selectLatestRelease(releases, false)
	assert.NotNil(t, latest)
	assert.Equal(t, "v1.0.1", latest.TagName)
}
