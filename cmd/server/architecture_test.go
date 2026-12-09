package main

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 架构守卫：把“层与层的依赖方向”和“出生时间只有一个入口”写成测试，改动破坏边界时直接失败，
// 而不是靠人记得。边界：cmd/server → api → engine → (pillars, storage)，只许向右依赖；pillars 不依赖项目内任何包。
func importsOf(t *testing.T, dir string) map[string][]string {
	t.Helper()
	out := map[string][]string{}
	files, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		af, err := parser.ParseFile(token.NewFileSet(), f, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, im := range af.Imports {
			p := strings.Trim(im.Path.Value, `"`)
			if strings.HasPrefix(p, "tbgo/") {
				out[f] = append(out[f], p)
			}
		}
	}
	return out
}

func TestPackageDependencyDirection(t *testing.T) {
	allowed := map[string][]string{
		"../../internal/storage": {},
		"../../internal/pillars": {}, // 四柱模块：只依赖第三方历法库，不依赖项目内任何包
		"../../internal/engine":  {"tbgo/internal/storage", "tbgo/internal/pillars"},
		"../../internal/api":     {"tbgo/internal/storage", "tbgo/internal/engine", "tbgo/internal/pillars"},
	}
	for dir, ok := range allowed {
		for f, imps := range importsOf(t, dir) {
			for _, p := range imps {
				found := false
				for _, a := range ok {
					found = found || p == a
				}
				if !found {
					t.Errorf("%s 依赖了 %s，违反 cmd → api → engine → (pillars, storage) 的单向依赖", filepath.Base(f), p)
				}
			}
		}
	}
}

// 出生时间的校验、真太阳时换算与四柱计算由 pillars 包（四柱模块）完成，api 只经 birth.go 的 BirthInput.Resolve 一处进入：
// 其他接口文件不得直接调用换算/起四柱函数，也不得用钟表时间直接排盘（须用 Resolve 得到的 Chart 走 engine.CalculateFromChart）。
func TestBirthTimeHasSingleEntry(t *testing.T) {
	files, _ := filepath.Glob("../../internal/api/*.go")
	forbidden := []string{
		"engine.CalculateFull(", "engine.CalculateFullAt(", "engine.ListDaYun(", "engine.DayunTiaowen(", "engine.ComputeZhangQishu(", "engine.MomentFromClock(",
		"pillars.Compute(", "pillars.ChartAt(", "pillars.ComputeSolarTime(", "pillars.NoCorrection(", "pillars.GetSiZhu(", "pillars.GetSiZhuAt(", "pillars.ListDaYunAt(",
	}
	for _, f := range files {
		base := filepath.Base(f)
		if strings.HasSuffix(base, "_test.go") || base == "birth.go" {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, bad := range forbidden {
			if strings.Contains(string(b), bad) {
				t.Errorf("%s 直接调用了 %s：出生时间必须经 BirthInput.Resolve 统一换算", base, bad)
			}
		}
	}
}
