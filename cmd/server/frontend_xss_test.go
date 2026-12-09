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
	for _, name := range []string{"public/index.html", "public/admin.html", "public/calibrate.html", "public/js/common.js", "public/js/session.js", "public/js/birth.js",
		"public/js/admin-core.js", "public/js/admin-verify.js", "public/js/admin-panel.js", "public/js/admin-db.js"} {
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
		// 页面用到 esc() 就必须能拿到它：自己定义，或加载共享的 /js/common.js
		if strings.HasSuffix(name, ".html") && strings.Contains(string(b), "esc(") &&
			!strings.Contains(string(b), "function esc(") && !strings.Contains(string(b), `src="/js/common.js"`) {
			t.Errorf("%s 用到了 esc() 但没有定义也没有加载 /js/common.js", name)
		}
	}
}

// 共享脚本拆出后的完整性：页面引用的 /js/*.js 都必须真实存在，并且同一个函数不能同时在页面和共享脚本里各定义一份
// （重复定义会让后加载的悄悄覆盖先加载的，正是之前“改一处漏两处”的来源）。
func TestSharedScriptsReferencedAndNotDuplicated(t *testing.T) {
	shared := map[string]string{}
	fn := regexp.MustCompile(`(?m)^(?:async )?function ([A-Za-z0-9_]+)\(`)
	for _, js := range []string{"public/js/common.js", "public/js/session.js", "public/js/birth.js"} {
		b, err := os.ReadFile(js)
		if err != nil {
			t.Fatalf("共享脚本缺失 %s: %v", js, err)
		}
		for _, m := range fn.FindAllStringSubmatch(string(b), -1) {
			if prev, dup := shared[m[1]]; dup {
				t.Errorf("函数 %s 在 %s 和 %s 中重复定义", m[1], prev, js)
			}
			shared[m[1]] = js
		}
	}
	// 后台页面专用脚本（admin.html 内联脚本拆出）：不是共享脚本，但同样不得重复定义共享函数，
	// 彼此之间也不得重名（后加载的会悄悄覆盖先加载的）。
	pageOnly := map[string]string{}
	for _, js := range []string{"public/js/admin-core.js", "public/js/admin-verify.js", "public/js/admin-panel.js", "public/js/admin-db.js"} {
		b, err := os.ReadFile(js)
		if err != nil {
			t.Fatalf("后台脚本缺失 %s: %v", js, err)
		}
		for _, m := range fn.FindAllStringSubmatch(string(b), -1) {
			if prev, dup := shared[m[1]]; dup {
				t.Errorf("后台脚本 %s 又定义了共享函数 %s（已在 %s）", js, m[1], prev)
			}
			if prev, dup := pageOnly[m[1]]; dup {
				t.Errorf("函数 %s 在 %s 和 %s 中重复定义", m[1], prev, js)
			}
			pageOnly[m[1]] = js
		}
	}
	src := regexp.MustCompile(`src="(/js/[a-z-]+\.js)"`)
	for _, page := range []string{"public/index.html", "public/admin.html", "public/calibrate.html"} {
		b, _ := os.ReadFile(page)
		for _, m := range src.FindAllStringSubmatch(string(b), -1) {
			if _, err := os.Stat("public" + m[1]); err != nil {
				t.Errorf("%s 引用了不存在的脚本 %s", page, m[1])
			}
		}
		for _, m := range fn.FindAllStringSubmatch(string(b), -1) {
			if js, dup := shared[m[1]]; dup {
				t.Errorf("%s 又定义了共享函数 %s（已在 %s）", page, m[1], js)
			}
		}
	}
}

// 后台脚本是按顺序逐个加载的经典脚本：函数声明不跨脚本提升，let/const 重名会让整份脚本 SyntaxError。
//  1. 页面启动调用 checkAuth() 的续体（onLoginSuccess → openAdminPanel）要用到后面脚本里的函数，
//     所以它必须是最后加载的脚本（admin-db.js）的最后一条语句；放进更早的脚本会在网络慢时把已登录的管理员踢回登录框。
//  2. 四个后台脚本之间、以及与共享脚本之间，顶层 let/const/function 不得重名。
func TestAdminScriptsBootstrapOrderAndNoDuplicateTopLevel(t *testing.T) {
	order := []string{"public/js/admin-core.js", "public/js/admin-verify.js", "public/js/admin-panel.js", "public/js/admin-db.js"}
	call := regexp.MustCompile(`(?m)^checkAuth\(\);`)
	decl := regexp.MustCompile(`(?m)^(?:async function|function|const|let|var) ([A-Za-z0-9_$]+)`)
	seen := map[string]string{}
	for _, name := range append([]string{"public/js/common.js", "public/js/session.js", "public/js/birth.js"}, order...) {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("读取 %s: %v", name, err)
		}
		src := string(b)
		last := name == order[len(order)-1]
		if n := len(call.FindAllString(src, -1)); last && n != 1 {
			t.Errorf("%s 必须恰好有一处顶层 checkAuth();，实际 %d 处", name, n)
		} else if !last && n != 0 {
			t.Errorf("%s 不得在顶层调用 checkAuth();（须放在最后加载的 admin-db.js 末尾）", name)
		}
		if last && !strings.HasSuffix(strings.TrimRight(src, "\n"), "checkAuth();") {
			t.Errorf("%s 的最后一条语句必须是 checkAuth();", name)
		}
		for _, m := range decl.FindAllStringSubmatch(src, -1) {
			if prev, dup := seen[m[1]]; dup {
				t.Errorf("顶层名称 %s 在 %s 和 %s 中重复定义", m[1], prev, name)
			}
			seen[m[1]] = name
		}
	}
}
