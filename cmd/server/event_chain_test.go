package main

import (
	"encoding/json"
	"github.com/gin-gonic/gin"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strings"
	"tbgo/internal/api"
	"testing"

	"tbgo/internal/engine"
)

// 库内条文存在“事件 × 岁”块：条文号 = 块基数 K + 10×岁（超 13000 减 12000）。
// 例：K=9971 的 4–70 岁全是“父母双亡”，每岁一条。
// 这是从 age_info 反推出来的库内算术结构（随机生辰无法给出，年龄标签吻合率随机水平约 1.6%）。
// 此测试把已验证的块锁住：任一块在其覆盖区间内带标签的位置上必须 ≥85% 吻合、且吻合条数达到下限。
func TestEventAgeChains(t *testing.T) {
	initTestEnv(t)
	for _, b := range engine.EventBlocks() {
		hit, tagged := 0, 0
		for a := b.Lo; a <= b.Hi; a++ {
			ages := engine.ArticleAges(engine.EventAgeNo(b.K, a))
			if len(ages) == 0 {
				continue
			}
			tagged++
			for _, v := range ages {
				if v == a {
					hit++
					break
				}
			}
		}
		rate := float64(hit) / float64(tagged)
		t.Logf("K=%-6d %-8s 吻合 %d/%d = %.0f%%", b.K, b.Label, hit, tagged, rate*100)
		// 门槛：区间内带标签位置 ≥85% 吻合，且吻合条数不少于区间长度的一半。
		if rate < 0.85 || hit < (b.Hi-b.Lo+1)/2 {
			t.Errorf("块 K=%d(%s) 吻合 %d/%d，低于门槛", b.K, b.Label, hit, tagged)
		}
	}
}

// 查表：9971 块 4 岁 = 10011“孝服重重，父母双亡”；K=60 块 10 岁 = 12160（超界回绕）；
// 区间外与未知事件必须报错，不给未验证的号。
func TestEventAgeLookup(t *testing.T) {
	initTestEnv(t)
	r, err := engine.EventAgeLookup("parents-die", 4)
	if err != nil || r.Number != 10011 || r.AgeCheck != engine.AgeMatch || r.Article == nil {
		t.Fatalf("parents-die 4岁 = %+v err=%v，应为 10011 且年龄吻合", r, err)
	}
	if !strings.Contains(r.Article.OriginalText, "父母双亡") {
		t.Errorf("10011 文字 = %q", r.Article.OriginalText)
	}
	r, err = engine.EventAgeLookup("mother-die", 10)
	if err != nil || r.Number != 12160 {
		t.Errorf("mother-die 10岁 = %+v err=%v，应为 12160", r, err)
	}
	if _, err = engine.EventAgeLookup("parents-die", 3); err == nil {
		t.Error("区间外（3 岁）应报错")
	}
	if _, err = engine.EventAgeLookup("parents-die", 71); err == nil {
		t.Error("区间外（71 岁）应报错")
	}
	if _, err = engine.EventAgeLookup("nope", 10); err == nil {
		t.Error("未知事件应报错")
	}
	if n := len(engine.EventBlocks()); n != 10 {
		t.Errorf("已验证事件块应为 10 个，实际 %d", n)
	}
}

func TestEventAgeEndpoints(t *testing.T) {
	initTestEnv(t)
	gin.SetMode(gin.TestMode)
	r := api.SetupRouter(filepath.Join("public"))
	get := func(url string) (int, map[string]any) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", url, nil)
		r.ServeHTTP(w, req)
		var m map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &m)
		return w.Code, m
	}
	if code, m := get("/api/event-age/blocks"); code != 200 || len(m["data"].([]any)) != 10 {
		t.Errorf("blocks code=%d body=%v", code, m)
	}
	code, m := get("/api/event-age/lookup?key=parents-die&age=4")
	if code != 200 || int(m["data"].(map[string]any)["number"].(float64)) != 10011 {
		t.Errorf("lookup code=%d body=%v", code, m)
	}
	for _, u := range []string{
		"/api/event-age/lookup?key=parents-die&age=3", "/api/event-age/lookup?key=nope&age=10",
		"/api/event-age/lookup?key=parents-die", "/api/event-age/lookup?key=parents-die&age=x",
	} {
		if code, _ := get(u); code != 400 {
			t.Errorf("%s 应返回 400，实际 %d", u, code)
		}
	}
}

// 父/母块的 1–9 岁没有岁标签，库文用中文数字（“二岁父亡”“一周刑母”）。
// 十九法秘解第五、六章的表与这些号同位；凡库文写明岁数的，必须等于块公式给的岁数。
func TestEventAgeEarlyYearsByText(t *testing.T) {
	initTestEnv(t)
	cn := map[rune]int{'一': 1, '二': 2, '三': 3, '四': 4, '五': 5, '六': 6, '七': 7, '八': 8, '九': 9}
	re := regexp.MustCompile(`([一二三四五六七八九])(?:周|岁)`)
	for _, key := range []string{"father-die", "mother-die"} {
		stated := 0
		for age := 1; age <= 9; age++ {
			r, err := engine.EventAgeLookup(key, age)
			if err != nil {
				t.Fatalf("%s %d 岁应在区间内：%v", key, age, err)
			}
			if r.Article == nil {
				t.Fatalf("%s %d 岁（%d）库里无条文", key, age, r.Number)
			}
			m := re.FindStringSubmatch(r.Article.OriginalText)
			if m == nil {
				continue // 如“岁未满旬”，不写具体岁数
			}
			stated++
			if got := cn[[]rune(m[1])[0]]; got != age {
				t.Errorf("%s %d 岁 → %d，库文 %q 写的是 %d 岁", key, age, r.Number, r.Article.OriginalText, got)
			}
		}
		if stated < 6 {
			t.Errorf("%s 1–9 岁中写明岁数的只有 %d 条，应不少于 6", key, stated)
		}
	}
	// 书例：12070 是母块 1 岁（书表印作 1207），12001 是父块 1 岁。
	if r, _ := engine.EventAgeLookup("mother-die", 1); r == nil || r.Number != 12070 {
		t.Errorf("母块 1 岁应为 12070，实际 %+v", r)
	}
	if r, _ := engine.EventAgeLookup("father-die", 1); r == nil || r.Number != 12001 {
		t.Errorf("父块 1 岁应为 12001，实际 %+v", r)
	}
}

// 书第十二章“木屯卦（丧原配妻之岁）”：12721 起每岁 +10，19–46 岁。
func TestEventAgeWifeDieBlock(t *testing.T) {
	initTestEnv(t)
	for age, want := range map[int]int{19: 12721, 20: 12731, 46: 12991} {
		r, err := engine.EventAgeLookup("wife-die", age)
		if err != nil || r.Number != want {
			t.Errorf("wife-die %d 岁 = %+v err=%v，应为 %d", age, r, err, want)
		}
	}
	if _, err := engine.EventAgeLookup("wife-die", 18); err == nil {
		t.Error("18 岁在书表之前，应报错")
	}
	if _, err := engine.EventAgeLookup("wife-die", 47); err == nil {
		t.Error("47 岁在书表之后，应报错")
	}
}
