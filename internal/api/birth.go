package api

import (
	"tbgo/internal/pillars"
)

// BirthInput 是所有“按出生时间排盘”的接口（排盘、皇极、坤集考刻）共用的出生信息：
// 钟表时间 + 出生地。出生时间怎么校验、怎么换算成真太阳时和节气（含立春）交接时刻，
// 全部在 pillars 包（四柱模块）的 Compute 一处实现，这里只做 JSON 绑定与转交，各接口不得各写一套。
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

// ResolvedBirth 是 Resolve 的结果：换算过程（给前端标注）、排盘用的出生时刻与完整的四柱 Chart。
type ResolvedBirth struct {
	Solar  pillars.SolarTimeResult
	Moment pillars.BirthMoment
	Chart  *pillars.Chart
}

// Resolve 转交 pillars.Compute：校验出生时间并求四柱。错误文案是纯参数校验信息，由调用方映射为 400。
func (in BirthInput) Resolve() (*ResolvedBirth, error) {
	ch, err := pillars.Compute(pillars.Input{
		Year: in.Year, Month: in.Month, Day: in.Day, Hour: in.Hour, Minute: in.Minute,
		PlaceID: in.PlaceID, Longitude: in.Longitude, Timezone: in.Timezone,
	})
	if err != nil {
		return nil, err
	}
	return &ResolvedBirth{Solar: ch.Solar, Moment: ch.Moment, Chart: ch}, nil
}
