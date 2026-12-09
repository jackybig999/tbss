package pillars

import (
	"fmt"
	"math"
	"time"
	_ "time/tzdata" // 内嵌 IANA 时区库：服务器没装 tzdata 也能取到各地的标准时偏移与 LMT 年份判断

	"github.com/6tail/lunar-go/SolarUtil"
	"github.com/6tail/lunar-go/calendar"
)

// SolarTimeInput 是钟表时间 + 出生地。
type SolarTimeInput struct {
	Year, Month, Day, Hour, Minute int
	Longitude                      float64 // 东经为正，西经为负，度
	Timezone                       string  // IANA 时区名，如 Asia/Shanghai
}

// SolarTimeResult 是换算结果与每一步的数字，供后台“验算”页和用户页标注。
type SolarTimeResult struct {
	Applied           bool    `json:"applied"`             // 是否做了真太阳时换算（false = 按所填钟表时间直接排盘）
	PlaceName         string  `json:"placeName,omitempty"` // 出生地名称（由接口层填写）
	Clock             string  `json:"clock"`               // 钟表时间 yyyy-mm-dd HH:MM
	Timezone          string  `json:"timezone"`            // 所用时区
	UTCOffsetMin      int     `json:"utcOffsetMin"`        // 标准时偏移（不含夏令时），分钟
	DSTMin            int     `json:"dstMin"`              // 恒为 0（系统不考虑夏令时，按标准时间换算；键保留以守契约）
	StdMeridian       float64 `json:"stdMeridian"`         // 时区标准经线（度）
	Longitude         float64 `json:"longitude"`           // 出生地经度（度）
	LonCorrectionSec  float64 `json:"lonCorrectionSec"`    // 经度修正（秒）= (经度 − 标准经线) × 240
	DSTCorrectionSec  float64 `json:"dstCorrectionSec"`    // 恒为 0（同上）
	EquationOfTimeSec float64 `json:"equationOfTimeSec"`   // 均时差（秒），视太阳时 − 平太阳时
	TotalSec          float64 `json:"totalSec"`            // 真太阳时 − 钟表时间（秒）
	SolarTime         string  `json:"solarTime"`           // 真太阳时 yyyy-mm-dd HH:MM:SS
	SolarHour         int     `json:"solarHour"`           // 真太阳时的“时”
	RolledToNextDay   bool    `json:"rolledToNextDay"`     // 真太阳时 ≥ 23:00，已按“第二天子时”进位
	Effective         struct {
		Year   int `json:"year"`
		Month  int `json:"month"`
		Day    int `json:"day"`
		Hour   int `json:"hour"`
		Minute int `json:"minute"`
	} `json:"effective"` // 实际用于排盘的日期与时分
	// Instant 是出生的绝对时刻，以北京时间表示（节气表的时间基准）；年柱、月柱按它判定节气交接。
	Instant struct {
		Year   int `json:"year"`
		Month  int `json:"month"`
		Day    int `json:"day"`
		Hour   int `json:"hour"`
		Minute int `json:"minute"`
		Second int `json:"second"`
	} `json:"instant"`
	InstantText string   `json:"instantText"` // 如 2023-11-03 22:50:00
	Notes       []string `json:"notes,omitempty"`
}

// Moment 转成排盘用的 BirthMoment（日、时柱用真太阳时，年、月柱用绝对时刻）。
func (r SolarTimeResult) Moment() BirthMoment {
	return BirthMoment{
		Year: r.Effective.Year, Month: r.Effective.Month, Day: r.Effective.Day, Hour: r.Effective.Hour, Minute: r.Effective.Minute,
		JieqiYear: r.Instant.Year, JieqiMonth: r.Instant.Month, JieqiDay: r.Instant.Day,
		JieqiHour: r.Instant.Hour, JieqiMinute: r.Instant.Minute, JieqiSecond: r.Instant.Second,
	}
}

func (r *SolarTimeResult) setInstant(y, m, d, h, mi, s int) {
	r.Instant.Year, r.Instant.Month, r.Instant.Day = y, m, d
	r.Instant.Hour, r.Instant.Minute, r.Instant.Second = h, mi, s
	r.InstantText = fmt.Sprintf("%04d-%02d-%02d %02d:%02d:%02d", y, m, d, h, mi, s)
}

// 节气表以北京时间（UTC+8，不含夏令时）为基准。
const beijingOffsetSec = 8 * 3600

const unixJD = 2440587.5 // Unix 纪元的儒略日

// 所有日历运算都经儒略日：与 lunar-go 一致（1582-10-15 之前按儒略历、之后按格里历），
// 且不使用 time.Time 的 UnixNano（年份超出 1678–2262 会溢出）。

func civilToUnixSec(y, m, d, h, mi, s int) float64 {
	return (SolarUtil.GetJulianDay(y, m, d, h, mi, s) - unixJD) * 86400
}

// jdSecToCivil 把“自 Unix 纪元起的秒数（按墙钟读数）”换算为年月日时分秒。
// 日期部分取整日的儒略日交给 lunar-go，时分秒自己算，避开它对秒进位到 60 的边界处理。
func jdSecToCivil(sec float64) (y, m, d, h, mi, s int) {
	sec = math.Round(sec)
	jdSec := sec + unixJD*86400 + 43200 // jd+0.5 对应的秒数
	day := math.Floor(jdSec / 86400)
	rem := int(jdSec - day*86400)
	sol := calendar.NewSolarFromJulianDay(day - 0.5) // 该日 00:00
	return sol.GetYear(), sol.GetMonth(), sol.GetDay(), rem / 3600, rem % 3600 / 60, rem % 60
}

func civilDateExists(y, m, d int) bool {
	if y < 1000 || y > 3000 || m < 1 || m > 12 || d < 1 {
		return false
	}
	if y == 1582 && m == 10 {
		return d <= 31 && !(d > 4 && d < 15)
	}
	return d <= SolarUtil.GetDaysOfMonth(y, m)
}

// nextCivilDay 下一个历法日（跨月、跨年、1582 年改历都按 lunar-go 的历法）。
func nextCivilDay(y, m, d int) (int, int, int) {
	sol := calendar.NewSolarFromJulianDay(SolarUtil.GetJulianDay(y, m, d, 0, 0, 0) + 1)
	return sol.GetYear(), sol.GetMonth(), sol.GetDay()
}

// EquationOfTimeSec 均时差（秒）：视太阳时 − 平太阳时。NOAA 通用算法（Meeus《Astronomical Algorithms》第 28 章的简化式）。
// utcSec 为自 Unix 纪元起的 UTC 秒数。
func EquationOfTimeSec(utc time.Time) float64 {
	return equationOfTimeAt(float64(utc.Unix()) + float64(utc.Nanosecond())/1e9)
}

func equationOfTimeAt(utcSec float64) float64 {
	jd := utcSec/86400 + unixJD
	t := (jd - 2451545.0) / 36525.0
	rad := math.Pi / 180
	l0 := math.Mod(280.46646+t*(36000.76983+t*0.0003032), 360)
	m := 357.52911 + t*(35999.05029-0.0001537*t)
	e := 0.016708634 - t*(0.000042037+0.0000001267*t)
	eps0 := 23 + (26+(21.448-t*(46.815+t*(0.00059-t*0.001813)))/60)/60
	eps := eps0 + 0.00256*math.Cos((125.04-1934.136*t)*rad)
	y := math.Tan(eps / 2 * rad)
	y *= y
	l0r, mr := l0*rad, m*rad
	eot := y*math.Sin(2*l0r) - 2*e*math.Sin(mr) + 4*e*y*math.Sin(mr)*math.Cos(2*l0r) -
		0.5*y*y*math.Sin(4*l0r) - 1.25*e*e*math.Sin(2*mr)
	return eot / rad * 4 * 60 // 弧度 → 度 → 分（×4）→ 秒
}

type zoneInfo struct {
	off  int    // 偏移（秒）
	abbr string // 缩写，如 CST、LMT
	dst  bool
}

func zoneAt(loc *time.Location, unix int64) zoneInfo {
	t := time.Unix(unix, 0).In(loc)
	name, off := t.Zone()
	return zoneInfo{off: off, abbr: name, dst: t.IsDST()}
}

// standardOffset 求夏令时段内某一时刻（unix 秒）的标准时偏移：沿时区库往回，取最近一段非夏令时的偏移。
// 夏令时段之前总有一段标准时（最多回溯 64 段）；找不到时退回“实际偏移 − 1 小时”。
func standardOffset(loc *time.Location, instant int64, cur zoneInfo) int {
	t := time.Unix(instant, 0).In(loc)
	for i := 0; i < 64; i++ { // 伦敦 1941–47 冬季也算夏令时，需要回溯十几段
		start, _ := t.ZoneBounds()
		if start.IsZero() {
			break
		}
		t = start.Add(-time.Second)
		if z := zoneAt(loc, t.Unix()); !z.dst {
			if z.abbr == "LMT" {
				break // 回溯到了地方平时：那不是标准时，退回下面的兜底
			}
			return z.off
		}
	}
	return cur.off - 3600
}

// resolveZone 由“钟表读数”（把读数当作 UTC 读数得到的秒数 civilSec）找出当时当地的时区偏移。
// 夏令时切换处可能出现不存在的钟表时刻（春季跳过的一小时）和出现两次的钟表时刻（秋季回拨的一小时）；系统不考虑夏令时，
// 这里只需要得到当时的标准时偏移（两种候选的标准时偏移相同），所以不存在/重复都不再单独提示。
func resolveZone(loc *time.Location, civilSec int64) zoneInfo {
	cands := []zoneInfo{zoneAt(loc, civilSec-86400), zoneAt(loc, civilSec+86400)}
	var valid []zoneInfo
	seen := map[int]bool{}
	for _, c := range cands {
		if seen[c.off] {
			continue
		}
		seen[c.off] = true
		if z := zoneAt(loc, civilSec-int64(c.off)); z.off == c.off {
			valid = append(valid, z)
		}
	}
	switch len(valid) {
	case 1:
		return valid[0]
	case 0:
		return cands[0] // 不存在：按切换前的偏移理解（钟表跳过去了）
	}
	// 重复：取先出现的那一次（偏移较大的，即夏令时那一次）；标准时偏移相同，不影响换算
	if valid[0].off >= valid[1].off {
		return valid[0]
	}
	return valid[1]
}

// ComputeSolarTime 把钟表时间换算为真太阳时，并按“真太阳时 ≥ 23:00 算第二天子时”给出实际排盘用的日期时分。
//
//	真太阳时 = UTC + 经度×4 分/度 + 均时差
//
// UTC 由 IANA 时区库给出的该地该日**标准时**偏移还原。**系统不考虑夏令时**（2026-12-09 使用者决定）：
// 一律把所填钟表时间当作标准时间；出生时当地若实行夏令时，请使用者自己把钟表时间减 1 小时再填，
// 换算说明（Notes）与 ChinaDSTNote 会给出提示与案例。
// 时区库里早于标准时制度的年份记为 LMT（地方平时）：此时钟表读数本身就是出生地的地方平均太阳时，
// 只需再加均时差，不再做经度修正。
func ComputeSolarTime(in SolarTimeInput) (SolarTimeResult, error) {
	var r SolarTimeResult
	if in.Longitude < -180 || in.Longitude > 180 || math.IsNaN(in.Longitude) {
		return r, fmt.Errorf("经度必须在 -180 到 180 之间")
	}
	if !civilDateExists(in.Year, in.Month, in.Day) {
		return r, fmt.Errorf("日期不存在或超出 1000–3000 年")
	}
	if in.Hour < 0 || in.Hour > 23 || in.Minute < 0 || in.Minute > 59 {
		return r, fmt.Errorf("钟表时间无效")
	}
	loc, err := time.LoadLocation(in.Timezone)
	if err != nil {
		return r, fmt.Errorf("不支持的时区 %q", in.Timezone)
	}

	civilSec := math.Round(civilToUnixSec(in.Year, in.Month, in.Day, in.Hour, in.Minute, 0))
	zone := resolveZone(loc, int64(civilSec))
	lmt := zone.abbr == "LMT"
	// 夏令时不还原：偏移取标准时偏移。夏令时不一定是整 1 小时（伦敦 1941–47 双重夏令时 +2、香港 +30 分、新加坡 +20 分），
	// 所以不用“实际偏移 − 3600”，而是沿时区库往回找该时刻之前最近一段非夏令时的偏移。
	wasDST := zone.dst && !lmt
	std := zone.off
	if wasDST {
		std = standardOffset(loc, int64(civilSec)-int64(zone.off), zone)
	}
	if lmt {
		std = int(math.Round(in.Longitude * 240)) // 地方平时：钟表读数 = 出生地平均太阳时
	}
	off := std

	utcSec := civilSec - float64(off)
	eot := equationOfTimeAt(utcSec)
	solarSec := utcSec + in.Longitude*240 + eot
	sy, sm, sd, sh, smin, ss := jdSecToCivil(solarSec)

	// 绝对时刻 → 北京时间，供节气交接判定
	by, bmo, bd, bh, bmi, bs := jdSecToCivil(utcSec + beijingOffsetSec)
	r.setInstant(by, bmo, bd, bh, bmi, bs)

	r.Applied = true
	r.Clock = fmt.Sprintf("%04d-%02d-%02d %02d:%02d", in.Year, in.Month, in.Day, in.Hour, in.Minute)
	r.Timezone = in.Timezone
	r.UTCOffsetMin = off / 60
	r.DSTMin = 0 // 恒为 0：系统不考虑夏令时，键为保持契约而保留
	r.Longitude = in.Longitude
	if lmt {
		r.StdMeridian = in.Longitude // 地方平时：标准经线就是出生地自己的经线，经度修正为 0
	} else {
		r.StdMeridian = float64(std) / 3600 * 15
	}
	r.LonCorrectionSec = (in.Longitude - r.StdMeridian) * 240
	r.DSTCorrectionSec = 0
	r.EquationOfTimeSec = eot
	r.TotalSec = r.LonCorrectionSec + r.DSTCorrectionSec + eot
	r.SolarTime = fmt.Sprintf("%04d-%02d-%02d %02d:%02d:%02d", sy, sm, sd, sh, smin, ss)
	r.SolarHour = sh

	ey, em, ed, eh := sy, sm, sd, sh
	if sh >= 23 {
		ey, em, ed = nextCivilDay(sy, sm, sd)
		eh = 0
		r.RolledToNextDay = true
	}
	r.Effective.Year, r.Effective.Month, r.Effective.Day = ey, em, ed
	r.Effective.Hour, r.Effective.Minute = eh, smin

	if wasDST {
		r.Notes = append(r.Notes, fmt.Sprintf("该地该日实行夏令时（钟表比标准时早，通常 1 小时）。系统不考虑夏令时，按所填时间当作标准时间换算；若 %02d:%02d 是夏令时钟表读数，请减 1 小时重填，例：16:50 请填 15:50", in.Hour, in.Minute))
	}
	if lmt {
		r.Notes = append(r.Notes, "该日期早于标准时制度，钟表读数按出生地地方平时（当地平均太阳时）处理，只加均时差，不做经度修正")
	}
	if in.Year < 1949 && !lmt {
		r.Notes = append(r.Notes, "1949 年前各地使用的时区并不统一，这里按 IANA 时区库给出的该地区记录换算，仅供参考")
	}
	if r.RolledToNextDay {
		r.Notes = append(r.Notes, "进位后排盘采用次日 0 时，分钟数保持不变；子时（23–1 时）内的先后不影响四柱")
	}
	return r, nil
}

// NoCorrection 不做真太阳时换算：按所填钟表时间直接排盘（仅用于对照古籍命例等场景）。
// “23 时起算第二天子时”的规则仍然适用，这样两种模式在子时前后的口径一致。
func NoCorrection(year, month, day, hour, minute int) SolarTimeResult {
	var r SolarTimeResult
	r.Clock = fmt.Sprintf("%04d-%02d-%02d %02d:%02d", year, month, day, hour, minute)
	r.SolarTime = fmt.Sprintf("%04d-%02d-%02d %02d:%02d:00", year, month, day, hour, minute)
	r.SolarHour = hour
	ey, em, ed, eh := year, month, day, hour
	if hour >= 23 {
		ey, em, ed = nextCivilDay(year, month, day)
		eh = 0
		r.RolledToNextDay = true
	}
	r.Effective.Year, r.Effective.Month, r.Effective.Day = ey, em, ed
	r.Effective.Hour, r.Effective.Minute = eh, minute
	r.setInstant(year, month, day, hour, minute, 0) // 无出生地时没有绝对时刻的概念：钟表时间即北京时间
	r.Notes = append(r.Notes, "未做真太阳时修正，按所填时间直接排盘")
	return r
}
