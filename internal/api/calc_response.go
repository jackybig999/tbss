package api

import (
	"tbgo/internal/engine"
	"tbgo/internal/pillars"
)

// 排盘接口（/api/calculate、/api/calculation/result、/api/calculation/full）的响应契约。
// 字段与 JSON 键逐一列出，不内嵌 engine 的结构体：引擎里新增字段不会悄悄进入对外响应，
// 对外键集合由 testdata/calc_response.golden 的键路径快照守住。

type calcResponse struct {
	Success bool     `json:"success"`
	Data    calcData `json:"data"`
}

type calcData struct {
	SolarTime       *pillars.SolarTimeResult `json:"solarTime"`
	Input           map[string]any           `json:"input"`
	Lunar           map[string]any           `json:"lunar"`
	Sizhu           engine.SiZhu             `json:"sizhu"`
	BaziNums        []engine.BaZiNumItem     `json:"baziNums"`
	TianShu         int                      `json:"tianShu"`
	DiShu           int                      `json:"diShu"`
	TianGua         string                   `json:"tianGua"`
	DiGua           string                   `json:"diGua"`
	NianYang        bool                     `json:"nianYang"`
	ShiChen         string                   `json:"shiChen"`
	GuaInfo         engine.GuaInfo           `json:"guaInfo"`
	PillarGua       engine.PillarGuaSet      `json:"pillarGua"`
	YuanTang        engine.YuanTangInfo      `json:"yuanTang"`
	XianTianLines   []int                    `json:"xianTianLines"`
	HouTianLines    []int                    `json:"houTianLines"`
	HouTianName     string                   `json:"houTianName"`
	HouTianFullName string                   `json:"houTianFullName"`
	HuNei           string                   `json:"huNei"`
	HuWai           string                   `json:"huWai"`
	HuNeiLines      []int                    `json:"huNeiLines"`
	HuWaiLines      []int                    `json:"huWaiLines"`
	HuGuaHe         string                   `json:"huGuaHe"`
	ShiYing         [2]int                   `json:"shiYing"`
	NayinInfo       map[string]string        `json:"nayinInfo"`
	ZhiYun          []engine.ZhiYunItem      `json:"zhiYun"`
	YaoHours        []string                 `json:"yaoHours"`
	Jiaze           engine.JiazeResult       `json:"jiaze"`

	HuangJi       calcHuangJi               `json:"huangJi"`
	HuangJiCalc   map[string]string         `json:"huangJiCalc"`
	Qinqi         map[string]any            `json:"qinqi"`
	LiuqinChuKe   []engine.LiuqinChuKeItem  `json:"liuqinChuKe"`
	HuangJiKaoKe  *engine.HuangJiKaoKeItem  `json:"huangJiKaoKe"`
	VideoMethod   *engine.VideoMethodResult `json:"videoMethod"`
	Book19First   *engine.Book19FirstResult `json:"book19First"`
	ZhiNianBranch engine.ZhiNianStatus      `json:"zhiNianBranch"`
	MingPan       engine.MingPanView        `json:"ming_pan"`
	YuanFlow      engine.MingPanView        `json:"yuan_flow"`
	LiuNian       engine.LiuNianView        `json:"liu_nian"`
	LiuNian14     engine.LiuNian14Result    `json:"liu_nian_14"`
	Tiaowen       calcTiaowen               `json:"tiaowen"`
}

// calcHuangJi 皇极易数摘要（heShu 与 yuanHui 同值，前端两个名字都在用）。
type calcHuangJi struct {
	System    string `json:"system"`
	Yuan      int    `json:"yuan"`
	Hui       int    `json:"hui"`
	Yun       int    `json:"yun"`
	Shi       int    `json:"shi"`
	HeShu     int    `json:"heShu"`
	YuanHui   int    `json:"yuanHui"`
	YunShiRev int    `json:"yunShiRev"`
}

// calcTiaowen 条文装配结果（与顶层同名字段并存，管理后台全步骤推导与用户端无差别解析）。
type calcTiaowen struct {
	MingPan      engine.MingPanView        `json:"ming_pan"`
	YuanFlow     engine.MingPanView        `json:"yuan_flow"`
	LiuNian      engine.LiuNianView        `json:"liu_nian"`
	LiuNian14    engine.LiuNian14Result    `json:"liu_nian_14"`
	HuangJi      engine.HuangJiView        `json:"huangji"`
	Qinqi        map[string]any            `json:"qinqi"`
	Kaoke8Ke     engine.Kaoke8Result       `json:"kaoke_8ke"`
	ZhangChunlai engine.ZhangChunlaiResult `json:"zhangchunlai"`
	SchoolFlag   engine.SchoolFlagResult   `json:"school_flag"`
}

// newCalcResponse 把一次排盘的各部分结果装配成响应。
func newCalcResponse(req *CalcRequest, r engine.FullCalcResult, hj engine.HuangJiResult, tw engine.TiaowenAssembly,
	qinqi map[string]any, liuqinChuKe []engine.LiuqinChuKeItem, huangJiKaoKe *engine.HuangJiKaoKeItem,
	videoMethod *engine.VideoMethodResult, book19First *engine.Book19FirstResult) calcResponse {
	return calcResponse{Success: true, Data: calcData{
		SolarTime: req.Solar,
		Input:     r.Input, Lunar: r.Lunar, Sizhu: r.Sizhu, BaziNums: r.BaziNums,
		TianShu: r.TianShu, DiShu: r.DiShu, TianGua: r.TianGua, DiGua: r.DiGua,
		NianYang: r.NianYang, ShiChen: r.ShiChen, GuaInfo: r.GuaInfo, PillarGua: r.PillarGua, YuanTang: r.YuanTang,
		XianTianLines: r.XianTianLines, HouTianLines: r.HouTianLines,
		HouTianName: r.HouTianName, HouTianFullName: r.HouTianFullName,
		HuNei: r.HuNei, HuWai: r.HuWai, HuNeiLines: r.HuNeiLines, HuWaiLines: r.HuWaiLines, HuGuaHe: r.HuGuaHe,
		ShiYing: r.ShiYing, NayinInfo: r.NayinInfo, ZhiYun: r.ZhiYun, YaoHours: r.YaoHours, Jiaze: r.Jiaze,
		HuangJi: calcHuangJi{
			System: "皇极易数（独立·太玄）",
			Yuan:   hj.Detail.Yuan, Hui: hj.Detail.Hui, Yun: hj.Detail.Yun, Shi: hj.Detail.Shi,
			HeShu: hj.Detail.YuanHui, YuanHui: hj.Detail.YuanHui, YunShiRev: hj.Detail.YunShiRev,
		},
		HuangJiCalc: hj.Detail.Calc,
		Qinqi:       qinqi, LiuqinChuKe: liuqinChuKe, HuangJiKaoKe: huangJiKaoKe,
		VideoMethod: videoMethod, Book19First: book19First,
		ZhiNianBranch: engine.ZhiNianBranchStatus(),
		MingPan:       tw.MingPan, YuanFlow: tw.YuanFlow, LiuNian: tw.LiuNian, LiuNian14: tw.LiuNian14,
		Tiaowen: calcTiaowen{
			MingPan: tw.MingPan, YuanFlow: tw.YuanFlow, LiuNian: tw.LiuNian, LiuNian14: tw.LiuNian14,
			HuangJi: tw.HuangJi, Qinqi: tw.Qinqi, Kaoke8Ke: tw.Kaoke8Ke,
			ZhangChunlai: tw.ZhangChunlai, SchoolFlag: tw.SchoolFlag,
		},
	}}
}
