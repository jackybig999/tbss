package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// 静态守卫：接口返回的自由文本字段拼进模板字符串或字符串拼接时，必须整体经过 esc()/escapeHtml()/jsArg()。
// 这不是完整的 XSS 证明，只防止已修复的典型字段被改回直接拼接。
// 已知盲区：不会发现“把本应是 HTML 片段的变量误转义”，那类问题靠人工审与页面渲染检查。
func TestFrontendFreeTextIsEscaped(t *testing.T) {
	tick := "`"
	fields := `username|real_name|email|phone|content|original_text|error|message|rule_key|description|category|gua_name|yuan_tang|huang_ji|birth_date|birth_time|session_id|note|system|text|aspects|hj_role|gz|letter|table|name|houTianName|houTianFullName|fullName`
	risky := regexp.MustCompile(`\$\{[^{}` + tick + `]*\b(` + fields + `)\b[^{}` + tick + `]*\}`)
	// 整个插值必须是一次完整的转义调用：${esc(...)}，不允许 ${esc(a)+b.content} 这种混写。
	safe := regexp.MustCompile(`^\$\{(esc|escapeHtml|jsArg|encodeURIComponent)\([^{}]*\)\}$`)
	concat := regexp.MustCompile(`\+\s*(?:data|err|c|r|it)\.(?:error|message|note|item|text|method|number|confidence|confidenceLevel|keHits|keLockHits)\b`)
	for _, name := range []string{"public/index.html", "public/admin.html", "public/calibrate.html"} {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("读取 %s: %v", name, err)
		}
		for _, m := range risky.FindAll(b, -1) {
			if strings.Contains(string(m), ".length") { // 只是长度比较
				continue
			}
			if !safe.Match(m) {
				t.Errorf("%s 存在未整体转义的自由文本插值: %s", name, m)
			}
		}
		for _, m := range concat.FindAll(b, -1) {
			t.Errorf("%s 存在未转义的字符串拼接: %s", name, m)
		}
		if _, ok := map[string]bool{"public/calibrate.html": true}[name]; ok && !strings.Contains(string(b), "function esc(") {
			t.Errorf("%s 缺少 esc 定义", name)
		}
	}
}
