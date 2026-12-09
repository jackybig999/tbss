package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"tbgo/internal/pillars"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestValidateBirthInput(t *testing.T) {
	cases := []struct {
		name            string
		y, mo, d, h, mi int
		wantErr         bool
	}{
		{"正常", 1990, 5, 15, 12, 30, false},
		{"闰日", 2000, 2, 29, 0, 0, false},
		{"下限", 1000, 1, 1, 0, 0, false},
		{"上限", 3000, 12, 31, 23, 59, false},
		{"2月31日", 1984, 2, 31, 8, 0, true},
		{"非闰年2月29日", 1900, 2, 29, 8, 0, true},
		{"4月31日", 1984, 4, 31, 8, 0, true},
		// 与 lunar-go 一致：1582 年 10 月 5–14 日不存在（改历），库遇到会 panic
		{"改历前一天", 1582, 10, 4, 8, 0, false},
		{"改历缺失日", 1582, 10, 5, 8, 0, true},
		{"改历缺失日末", 1582, 10, 14, 8, 0, true},
		{"改历后首日", 1582, 10, 15, 8, 0, false},
		{"10月31日", 1582, 10, 31, 8, 0, false},
		{"儒略历闰日", 1500, 2, 29, 8, 0, false}, // 库按儒略历计 1500 为闰年
		{"格里历非闰", 1700, 2, 29, 8, 0, true},
		{"年份过小", 999, 1, 1, 0, 0, true},
		{"年份过大", 3001, 1, 1, 0, 0, true},
		{"月份0", 1990, 0, 1, 0, 0, true},
		{"月份13", 1990, 13, 1, 0, 0, true},
		{"日期0", 1990, 1, 0, 0, 0, true},
		{"时24", 1990, 1, 1, 24, 0, true},
		{"时-1", 1990, 1, 1, -1, 0, true},
		{"分60", 1990, 1, 1, 0, 60, true},
		{"分-1", 1990, 1, 1, 0, -1, true},
	}
	for _, c := range cases {
		err := pillars.ValidateClock(c.y, c.mo, c.d, c.h, c.mi)
		if (err != nil) != c.wantErr {
			t.Errorf("%s: err=%v, wantErr=%v", c.name, err, c.wantErr)
		}
	}
}

func TestValidateAge(t *testing.T) {
	for _, age := range []int{0, 1, 60, maxAge} {
		if err := validateAge(age); err != nil {
			t.Errorf("age %d 应通过: %v", age, err)
		}
	}
	for _, age := range []int{-1, maxAge + 1, 99999999} {
		if err := validateAge(age); err == nil {
			t.Errorf("age %d 应被拒绝", age)
		}
	}
}

// 非法入参必须在到达引擎之前被拒绝为 400：age 过大会让 lunar-go 持锁 panic，造成全站排盘永久挂死。
func TestCalculateRejectsBadInputBeforeEngine(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/calc", HandleCalculationResult)
	r.POST("/calibrate", HandleCalibrate)
	r.GET("/huangji", HandleHuangJi)

	post := func(path, body string) int {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		return w.Code
	}
	get := func(url string) int {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, url, nil))
		return w.Code
	}

	bad := []struct{ name, path, body string }{
		{"age 超大", "/calc", `{"year":1984,"month":3,"day":27,"hour":8,"minute":0,"gender":"男","age":99999999}`},
		{"age 为负", "/calc", `{"year":1984,"month":3,"day":27,"hour":8,"minute":0,"gender":"男","age":-3}`},
		{"2月31日", "/calc", `{"year":1984,"month":2,"day":31,"hour":8,"minute":0,"gender":"男"}`},
		{"分钟99", "/calc", `{"year":1984,"month":3,"day":27,"hour":8,"minute":99,"gender":"男"}`},
		{"考刻 2月31日", "/calibrate", `{"year":1984,"month":2,"day":31,"hour":8,"minute":0}`},
		{"考刻 年份过大", "/calibrate", `{"year":99999999,"month":3,"day":27,"hour":8,"minute":0}`},
		{"考刻 月份13", "/calibrate", `{"year":1984,"month":13,"day":27,"hour":8,"minute":0}`},
		{"考刻 性别非法", "/calibrate", `{"year":1984,"month":3,"day":27,"hour":8,"minute":0,"gender":"x"}`},
	}
	for _, c := range bad {
		if code := post(c.path, c.body); code != http.StatusBadRequest {
			t.Errorf("%s: 期望 400，实际 %d", c.name, code)
		}
	}
	for name, url := range map[string]string{
		"皇极 age 超大": "/huangji?year=1984&month=3&day=27&hour=8&minute=0&age=99999999",
		"皇极 2月31日":  "/huangji?year=1984&month=2&day=31&hour=8",
		"皇极 年份过大":   "/huangji?year=99999999&month=3&day=27",
		"皇极 性别非法":   "/huangji?year=1984&month=3&day=27&gender=x",
	} {
		if code := get(url); code != http.StatusBadRequest {
			t.Errorf("%s: 期望 400，实际 %d", name, code)
		}
	}
}

// queryTime（求测时柱）只认空或六十甲子；农历月日范围在信任边界校验，非法值 400 而不是被静默忽略。
func TestCalculateRejectsBadQueryFields(t *testing.T) {
	f := newFullFixture(t)
	base := `"year":1990,"month":5,"day":15,"hour":12,"minute":30,"gender":"男","age":0`
	bad := []string{
		`"queryTime":"2026-06-01"`, `"queryTime":"甲丑"`, `"queryTime":"甲"`, `"queryTime":"甲子子"`, `"queryTime":" 甲子"`,
		`"lunarMonth":13,"lunarDay":1`, `"lunarMonth":-1,"lunarDay":1`, `"lunarMonth":4,"lunarDay":31`, `"lunarMonth":4,"lunarDay":-2`,
	}
	for _, extra := range bad {
		if code, _ := f.call("POST", "/api/calculate", "", "{"+base+","+extra+"}"); code != http.StatusBadRequest {
			t.Errorf("%s 应 400，实际 %d", extra, code)
		}
	}
	good := []string{`"queryTime":""`, `"queryTime":"甲子"`, `"queryTime":"癸亥"`, `"lunarMonth":4,"lunarDay":21`, `"lunarMonth":12,"lunarDay":30`, `"lunarMonth":0,"lunarDay":0`}
	for _, extra := range good {
		if code, _ := f.call("POST", "/api/calculate", "", "{"+base+","+extra+"}"); code != http.StatusOK {
			t.Errorf("%s 应 200，实际 %d", extra, code)
		}
	}
}
