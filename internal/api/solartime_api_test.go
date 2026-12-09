package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/6tail/lunar-go/calendar"
	"github.com/gin-gonic/gin"

	"tbgo/internal/engine"
	"tbgo/internal/pillars"
)

func newTestContext(w *httptest.ResponseRecorder, body string) (*gin.Context, *gin.Engine) {
	gin.SetMode(gin.TestMode)
	c, e := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	return c, e
}

// 不连库的轻量夹具：只验证真太阳时换算与响应字段，所以直接调用解析函数。
func solarReq(t *testing.T, body string) (*CalcRequest, error) {
	t.Helper()
	w := httptest.NewRecorder()
	c, _ := newTestContext(w, body)
	return parseCalcRequest(c)
}

func TestResolveBirthTimeWithPlace(t *testing.T) {
	// 北京 2026-05-15 12:30：真太阳时比钟表早约 10.7 分钟，仍是午时，日期不变
	req, err := solarReq(t, `{"year":2026,"month":5,"day":15,"hour":12,"minute":30,"gender":"男","placeId":"beijing"}`)
	if err != nil {
		t.Fatal(err)
	}
	s := req.Solar
	if s == nil || !s.Applied || s.PlaceName != "北京" || s.Clock != "2026-05-15 12:30" {
		t.Fatalf("换算结果不对: %+v", s)
	}
	if s.TotalSec > -9*60 || s.TotalSec < -13*60 {
		t.Errorf("北京 5 月中旬真太阳时差 %.1f 分，期望约 -10.7", s.TotalSec/60)
	}
	if req.Hour != 12 || req.Minute != 19 || req.Day != 15 {
		t.Errorf("排盘用时间应是真太阳时 12:19，实际 %d:%02d 日%d", req.Hour, req.Minute, req.Day)
	}
}

func TestResolveBirthTimeRollsToNextDayZi(t *testing.T) {
	// 11 月初均时差 +16 分：钟表 22:50（东经 120）→ 真太阳时 23:06 → 第二天子时
	req, err := solarReq(t, `{"year":2023,"month":11,"day":3,"hour":22,"minute":50,"gender":"男","longitude":120,"timezone":"Asia/Shanghai"}`)
	if err != nil {
		t.Fatal(err)
	}
	if !req.Solar.RolledToNextDay || req.Day != 4 || req.Hour != 0 {
		t.Errorf("应进位到 11-04 0 时: %+v day=%d hour=%d", req.Solar, req.Day, req.Hour)
	}
	// 不给出生地：按钟表时间，23 时同样起算第二天子时（口径一致）
	req, err = solarReq(t, `{"year":2023,"month":6,"day":3,"hour":23,"minute":10,"gender":"男"}`)
	if err != nil {
		t.Fatal(err)
	}
	if req.Solar.Applied || !req.Solar.RolledToNextDay || req.Day != 4 || req.Hour != 0 {
		t.Errorf("无出生地时 23 点应进位且 applied=false: %+v", req.Solar)
	}
}

func TestResolveBirthTimeRejects(t *testing.T) {
	for name, body := range map[string]string{
		"未知出生地": `{"year":2023,"month":6,"day":3,"hour":10,"minute":0,"gender":"男","placeId":"atlantis"}`,
		"经度越界":  `{"year":2023,"month":6,"day":3,"hour":10,"minute":0,"gender":"男","longitude":181}`,
		"非法时区":  `{"year":2023,"month":6,"day":3,"hour":10,"minute":0,"gender":"男","longitude":120,"timezone":"../../etc/passwd"}`,
		"白名单外":  `{"year":2023,"month":6,"day":3,"hour":10,"minute":0,"gender":"男","longitude":120,"timezone":"UTC"}`,
	} {
		if _, err := solarReq(t, body); err == nil {
			t.Errorf("%s 应被拒绝", name)
		}
	}
	// placeId=none 等同不修正
	req, err := solarReq(t, `{"year":2023,"month":6,"day":3,"hour":10,"minute":5,"gender":"男","placeId":"none"}`)
	if err != nil || req.Solar.Applied || req.Hour != 10 || req.Minute != 5 {
		t.Errorf("placeId=none 应原样排盘: %+v %v", req.Solar, err)
	}
}

func TestCalendarEndpoints(t *testing.T) {
	r := SetupRouterWithOptions("", DefaultRouterOptions())
	get := func(path string) (int, map[string]any) {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		var out map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out
	}
	code, out := get("/api/calendar/places")
	places, _ := out["data"].(map[string]any)["places"].([]any)
	if code != 200 || len(places) < 50 {
		t.Fatalf("places: %d, %d 条", code, len(places))
	}
	code, out = get("/api/calendar/info?year=2023&month=4&day=1")
	text, _ := out["data"].(map[string]any)["text"].(string)
	if code != 200 || !strings.Contains(text, "闰2月") || !strings.Contains(text, "正是闰月") {
		t.Errorf("2023-04-01 应提示闰2月且正在闰月内: %d %s", code, text)
	}
	// 短字段：农历一句话、闰月简述（界面用）
	d, _ := out["data"].(map[string]any)
	if lunar, _ := d["lunar"].(string); lunar != "癸卯年闰二月十一" {
		t.Errorf("2023-04-01 的 lunar 应为 癸卯年闰二月十一: %q", lunar)
	}
	if leaps, _ := d["leaps"].([]any); len(leaps) != 1 || !strings.HasPrefix(fmt.Sprint(leaps[0]), "癸卯年闰2月：") {
		t.Errorf("2023-04-01 的 leaps 应只有一条癸卯年闰2月: %v", d["leaps"])
	}
	// 1986–1991 夏令时期间：只提示，不影响其它字段；期外不出现该字段
	code, out = get("/api/calendar/info?year=1988&month=8&day=7")
	note, _ := out["data"].(map[string]any)["dstNote"].(string)
	if code != 200 || !(strings.Contains(note, "比标准时早 1 小时") && strings.Contains(note, "不考虑夏令时")) {
		t.Errorf("1988-08-07 应有夏令时提示: %d %q", code, note)
	}
	code, out = get("/api/calendar/info?year=1988&month=12&day=1")
	if _, has := out["data"].(map[string]any)["dstNote"]; code != 200 || has {
		t.Errorf("1988-12-01 不应有夏令时提示: %d %v", code, out["data"])
	}
	for _, bad := range []string{"/api/calendar/info?year=abc&month=1&day=1", "/api/calendar/info?year=5000&month=1&day=1", "/api/calendar/info?year=2023&month=2&day=30", "/api/calendar/info"} {
		if code, _ := get(bad); code != http.StatusBadRequest {
			t.Errorf("%s 应 400，实际 %d", bad, code)
		}
	}
}

// 年、月柱按节气交接的绝对时刻（北京时间）判定，日、时柱按真太阳时：
// 乌鲁木齐（87.62°E）的真太阳时比北京时间早约 2 小时。取 2023 年立春（北京时间中午前后）之后 1 小时出生：
// 绝对时刻已过立春，年柱应是癸卯、月柱寅月；但真太阳时仍在立春之前——若整盘都用真太阳时（旧口径）会得到壬寅年丑月。
// 时柱按真太阳时，与钟表时间所在时辰不同。
func TestJieqiUsesAbsoluteInstantButHourUsesSolarTime(t *testing.T) {
	lichun := calendar.NewSolar(2023, 3, 1, 12, 0, 0).GetLunar().GetJieQiTable()["立春"] // 北京时间
	if lichun == nil || lichun.GetYear() != 2023 || lichun.GetMonth() != 2 {
		t.Fatalf("没有取到 2023 立春: %v", lichun)
	}
	if h := lichun.GetHour(); h < 9 || h > 15 {
		t.Fatalf("测试前提：立春应在白天，实际 %s", lichun.ToYmdHms())
	}
	clock := calendar.NewSolarFromJulianDay(lichun.GetJulianDay() + 1.0/24) // 立春后 1 小时
	body := fmt.Sprintf(`{"year":%d,"month":%d,"day":%d,"hour":%d,"minute":%d,"gender":"男","placeId":"urumqi"}`,
		clock.GetYear(), clock.GetMonth(), clock.GetDay(), clock.GetHour(), clock.GetMinute())
	req, err := solarReq(t, body)
	if err != nil {
		t.Fatal(err)
	}
	if req.Solar.Instant.Day != clock.GetDay() || req.Solar.Instant.Hour != clock.GetHour() {
		t.Errorf("绝对时刻(北京时间)应等于所填钟表时间: %+v vs %s", req.Solar.Instant, clock.ToYmdHms())
	}
	calc := engine.CalculateFromChart(req.Chart, "男")
	if calc.Sizhu.Nian.Gan+calc.Sizhu.Nian.Zhi != "癸卯" || calc.Sizhu.Yue.Zhi != "寅" {
		t.Errorf("立春后年柱应为癸卯、月柱寅月（按绝对时刻），实际 %v %v", calc.Sizhu.Nian, calc.Sizhu.Yue)
	}
	naive := engine.CalculateFull(req.Chart.Moment.Year, req.Chart.Moment.Month, req.Chart.Moment.Day, req.Chart.Moment.Hour, req.Chart.Moment.Minute, "男")
	if naive.Sizhu.Nian.Gan+naive.Sizhu.Nian.Zhi != "壬寅" || naive.Sizhu.Yue.Zhi != "丑" {
		t.Fatalf("测试前提不成立：真太阳时应仍在立春之前（壬寅年丑月），实际 %v %v", naive.Sizhu.Nian, naive.Sizhu.Yue)
	}
	clockPillars := engine.CalculateFull(clock.GetYear(), clock.GetMonth(), clock.GetDay(), clock.GetHour(), clock.GetMinute(), "男")
	if calc.Sizhu.Shi == clockPillars.Sizhu.Shi {
		t.Errorf("时柱应按真太阳时，而不是钟表时间: %+v", calc.Sizhu.Shi)
	}
	if calc.Sizhu.Ri != naive.Sizhu.Ri || calc.Sizhu.Shi != naive.Sizhu.Shi {
		t.Errorf("日柱、时柱应与真太阳时口径一致")
	}
}

// 无出生地（含古籍命例）时，主流程的四柱与旧函数 GetSiZhu（按日期比较节气的旧口径）一致——
// 所取命例都不在节气当天，所以新旧口径不应有差别；节气当天的差别见 TestJieqiBoundaryIsExactToTheSecond。
func TestNoPlaceKeepsLegacyPillars(t *testing.T) {
	for _, c := range [][5]int{{1988, 7, 11, 1, 30}, {1985, 4, 2, 11, 30}, {1985, 3, 22, 9, 30}, {2010, 8, 24, 11, 30}, {1917, 6, 29, 1, 30}, {1990, 5, 15, 12, 30}} {
		req, err := solarReq(t, fmt.Sprintf(`{"year":%d,"month":%d,"day":%d,"hour":%d,"minute":%d,"gender":"男"}`, c[0], c[1], c[2], c[3], c[4]))
		if err != nil {
			t.Fatal(err)
		}
		got := engine.CalculateFromChart(req.Chart, "男").Sizhu
		old, _ := pillars.GetSiZhu(c[0], c[1], c[2], c[3], c[4])
		if got != old {
			t.Errorf("%v 无出生地四柱 %+v 与旧口径 %+v 不一致", c, got, old)
		}
	}
}

// 大运按出生的绝对时刻推排：出生地与北京时间落在立春两侧时，大运必须与“同一绝对时刻、无修正”的命盘一致，
// 而不能按真太阳时重新建年柱月柱（会按壬寅年丑月顺逆起运）。
func TestDaYunUsesAbsoluteInstant(t *testing.T) {
	lichun := calendar.NewSolar(2023, 3, 1, 12, 0, 0).GetLunar().GetJieQiTable()["立春"]
	clock := calendar.NewSolarFromJulianDay(lichun.GetJulianDay() + 1.0/24)
	req, err := solarReq(t, fmt.Sprintf(`{"year":%d,"month":%d,"day":%d,"hour":%d,"minute":%d,"gender":"男","placeId":"urumqi"}`,
		clock.GetYear(), clock.GetMonth(), clock.GetDay(), clock.GetHour(), clock.GetMinute()))
	if err != nil {
		t.Fatal(err)
	}
	got := req.Chart.DaYun("男")
	sameInstant := engine.ListDaYun(clock.GetYear(), clock.GetMonth(), clock.GetDay(), clock.GetHour(), clock.GetMinute(), "男")
	wrong := engine.ListDaYun(req.Chart.Moment.Year, req.Chart.Moment.Month, req.Chart.Moment.Day, req.Chart.Moment.Hour, req.Chart.Moment.Minute, "男")
	if len(got) == 0 || len(got) != len(sameInstant) {
		t.Fatalf("大运行数异常: %d vs %d", len(got), len(sameInstant))
	}
	for i := range got {
		if got[i].GanZhi != sameInstant[i].GanZhi || got[i].StartAge != sameInstant[i].StartAge {
			t.Errorf("第 %d 步大运 %+v 应与同一绝对时刻的 %+v 一致", i, got[i], sameInstant[i])
		}
	}
	if got[0].GanZhi == wrong[0].GanZhi && got[1].GanZhi == wrong[1].GanZhi {
		t.Fatalf("测试前提不成立：按真太阳时（壬寅年丑月）推排的大运应与正确结果不同: %+v / %+v", got[:2], wrong[:2])
	}
	// 经整条装配链（AssembleTiaowen → 张椿来大运）也要走同一时刻
	calc := engine.CalculateFromChart(req.Chart, "男")
	tw := engine.AssembleTiaowen(calc.Sizhu, &calc.GuaInfo, engine.AssemblyExtra{
		Gender: "男", InputYear: req.Year, InputMonth: req.Month, InputDay: req.Day, InputHour: req.Hour, InputMinute: req.Minute, Chart: req.Chart,
	})
	if len(tw.LiuNian.Dayun) == 0 || tw.LiuNian.Dayun[0].GanZhi != sameInstant[0].GanZhi {
		t.Errorf("装配链的大运应与绝对时刻一致: %+v", tw.LiuNian.Dayun)
	}
}

// 绝对时刻（北京时间）也必须在支持范围内：东八区以东、1000-01-01 凌晨出生，绝对时刻会落到 999 年。
func TestInstantRangeChecked(t *testing.T) {
	_, err := solarReq(t, `{"year":1000,"month":1,"day":1,"hour":0,"minute":30,"gender":"男","longitude":139.69,"timezone":"Asia/Tokyo"}`)
	if err == nil || !strings.Contains(err.Error(), "绝对时刻") {
		t.Errorf("应因绝对时刻超出范围而拒绝: %v", err)
	}
}

// 三个按出生时间排盘的接口走同一个入口：都能接受 placeId，都拒绝非法出生地。
func TestBirthEndpointsShareResolver(t *testing.T) {
	r := SetupRouterWithOptions("", DefaultRouterOptions())
	do := func(method, path, body string) int {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		return w.Code
	}
	// 非法出生地：三处都应 400（不会因为各写一套而漏校验）
	if c := do("GET", "/api/calculation/huangji?year=2000&month=1&day=1&hour=12&placeId=atlantis", ""); c != 400 {
		t.Errorf("huangji 非法出生地: %d", c)
	}
	if c := do("POST", "/api/calculation/calibrate", `{"year":2000,"month":1,"day":1,"hour":0,"minute":0,"gender":"男","placeId":"atlantis"}`); c != 400 {
		t.Errorf("calibrate 非法出生地: %d", c)
	}
	if c := do("POST", "/api/calculate", `{"year":2000,"month":1,"day":1,"hour":12,"minute":0,"gender":"男","placeId":"atlantis"}`); c != 400 {
		t.Errorf("calculate 非法出生地: %d", c)
	}
	// 0 点 0 分是合法时间，不能被当成缺失（旧考刻接口曾按“是否为 0”判断）
	if c := do("POST", "/api/calculation/calibrate", `{"birthTime":{"year":2000,"month":1,"day":1,"hour":0,"minute":0},"gender":"男","placeId":"none"}`); c == 400 {
		t.Errorf("calibrate 0 点 0 分被当成缺失: %d", c)
	}
}

// 坤集考刻与排盘走同一个出生时间入口，响应里带同样的真太阳时换算过程。
func TestCalibrateReturnsSolarTime(t *testing.T) {
	r := SetupRouterWithOptions("", DefaultRouterOptions())
	w := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/calculation/calibrate", strings.NewReader(
		`{"year":1988,"month":6,"day":15,"hour":14,"minute":0,"gender":"男","placeId":"beijing","fatherZodiac":"龙","motherZodiac":"鸡"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("考刻应返回 200（database/mldata.db 已随仓库提交，不是夹具不可用）: %d %.100s", w.Code, w.Body.String())
	}
	var out map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	st, _ := out["solarTime"].(map[string]any)
	if st == nil || st["applied"] != true || st["placeName"] != "北京" {
		t.Errorf("考刻响应缺少真太阳时换算: %v", out["solarTime"])
	}
}
