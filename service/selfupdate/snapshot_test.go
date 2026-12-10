package selfupdate

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPrevVersionForTargetSkipsStaleHop(t *testing.T) {
	// 磁盘仍是 1.0.6→1.0.7，正在升 1.0.8：不应暴露旧 FromVer。
	assert.Empty(t, prevVersionForTarget("v1.0.6", "v1.0.7", "v1.0.8"))
	// Apply 后磁盘已是 1.0.7→1.0.8：应暴露本次起点。
	assert.Equal(t, "v1.0.7", prevVersionForTarget("v1.0.7", "v1.0.8", "v1.0.8"))
	// 空目标时保留历史 from（idle 回填 Target 前的兜底）。
	assert.Equal(t, "v1.0.6", prevVersionForTarget("v1.0.6", "v1.0.7", ""))
}
