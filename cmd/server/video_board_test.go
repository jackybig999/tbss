package main

import (
	"strings"
	"testing"

	"tbgo/internal/engine"
)

// 视频白板展示的条文 4381“黄莺出谷，载迁乔木。”与库内逐字相符（局部核验，不代表整库同版）。
func TestVideoBoardTextMatchesLibrary(t *testing.T) {
	initTestEnv(t)
	a := engine.ArticleLite(4381)
	if a == nil || !strings.Contains(a.OriginalText, "黄莺出谷，载迁乔木") {
		t.Fatalf("库内 4381 = %+v，应含“黄莺出谷，载迁乔木”", a)
	}
}
