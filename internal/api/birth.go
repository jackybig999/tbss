package api

import (
	"fmt"

	"tbgo/internal/pillars"
)

// BirthInput 是所有“按出生时间排盘”的接口（排盘、皇极、坤集考刻）共用的出生信息：
// 钟表时间 + 出生地。出生时间怎么校验、怎么换算成真太阳时和节气交接时刻，只在 Resolve 一处实现，
// 各接口不得各写一套。
type BirthInput struct {
	Year   int `json:"year"`
	Month  int `json:"month"`
	Day    int `json:"day"`
	Hour   int `json:"hour"`
	Minute int `json:"minute"`

	// 出生地：placeId（出生地表里的 id）或 longitude+timezone 指定后，按真太阳时排盘；
	// 都不给（或 placeId 为 "none"）则按所填钟表时间直接排盘。
	PlaceID   string   `json:"placeId"`
	Longitude *float64 `json:"longitude"`
	Timezone  string   `json:"timezone"`
}

// ResolvedBirth 是 Resolve 的结果：换算过程（给前端标注）和排盘用的出生时刻。
type ResolvedBirth struct {
	Solar  pillars.SolarTimeResult
	Moment pillars.BirthMoment
}

// Resolve 校验出生时间并换算：
//
//	日柱、时柱及后续排盘 —— 真太阳时（≥23 时算第二天子时）；
//	年柱、月柱           —— 出生的绝对时刻（北京时间）与节气交接时刻比对。
func (in BirthInput) Resolve() (*ResolvedBirth, error) {
	if err := validateBirthInput(in.Year, in.Month, in.Day, in.Hour, in.Minute); err != nil {
		return nil, err
	}
	var res pillars.SolarTimeResult
	switch {
	case in.PlaceID != "" && in.PlaceID != "none":
		p, ok := pillars.FindPlace(in.PlaceID)
		if !ok {
			return nil, fmt.Errorf("未知的出生地 %q", in.PlaceID)
		}
		r, err := pillars.ComputeSolarTime(pillars.SolarTimeInput{Year: in.Year, Month: in.Month, Day: in.Day, Hour: in.Hour, Minute: in.Minute, Longitude: p.Lon, Timezone: p.TZ})
		if err != nil {
			return nil, err
		}
		r.PlaceName = p.Name
		res = r
	case in.Longitude != nil:
		tz := in.Timezone
		if tz == "" {
			tz = "Asia/Shanghai"
		}
		if !pillars.IsAllowedTimezone(tz) {
			return nil, fmt.Errorf("不支持的时区 %q", tz)
		}
		r, err := pillars.ComputeSolarTime(pillars.SolarTimeInput{Year: in.Year, Month: in.Month, Day: in.Day, Hour: in.Hour, Minute: in.Minute, Longitude: *in.Longitude, Timezone: tz})
		if err != nil {
			return nil, err
		}
		r.PlaceName = "手动输入经度"
		res = r
	default:
		res = pillars.NoCorrection(in.Year, in.Month, in.Day, in.Hour, in.Minute)
	}
	e := res.Effective
	if err := validateBirthInput(e.Year, e.Month, e.Day, e.Hour, e.Minute); err != nil {
		return nil, fmt.Errorf("换算后的排盘时间无效: %w", err)
	}
	// 绝对时刻（北京时间）也要在 lunar-go 的年份范围内：东八区以东的地点在 1000-01-01 凌晨出生会落到 999 年
	in2 := res.Instant
	if err := validateBirthInput(in2.Year, in2.Month, in2.Day, in2.Hour, in2.Minute); err != nil {
		return nil, fmt.Errorf("绝对时刻（北京时间 %s）超出支持范围: %w", res.InstantText, err)
	}
	return &ResolvedBirth{Solar: res, Moment: res.Moment()}, nil
}
