package api

import (
	"context"
	cryptorand "crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"tbgo/internal/engine"
	"tbgo/internal/storage"
	"time"

	"github.com/6tail/lunar-go/SolarUtil"
	"github.com/gin-gonic/gin"
)

type CalcRequest struct {
	BirthInput          // 出生时间与出生地（所有排盘类接口共用，见 birth.go）
	Gender       string `json:"gender"`
	Age          int    `json:"age"`
	BenMing      int    `json:"benMing"`
	FatherZodiac string `json:"fatherZodiac"`
	MotherZodiac string `json:"motherZodiac"`
	Siblings     *int   `json:"siblings"`
	Brothers     []any  `json:"brothers"`
	ChildZodiac  string `json:"childZodiac"`
	ChildSex     string `json:"childSex"`
	SpouseZodiac string `json:"spouseZodiac"`
	LunarMonth   int    `json:"lunarMonth"`
	LunarDay     int    `json:"lunarDay"`
	IsLeap       bool   `json:"isLeap"`
	QueryTime    string `json:"queryTime"`
	FuSang       string `json:"fu_sang"`
	MuSang       string `json:"mu_sang"`
	BrothersN    *int   `json:"brothers_n"`
	WifeAlive    string `json:"wife_alive"`
	SonsN        *int   `json:"sons_n"`
	VideoBasis   int    `json:"videoBasis"` // 视频法：已选定的四位基数（可选，0 表示不演算）
	DaughtersN   *int   `json:"daughters_n"`
	ChildCount   *int   `json:"child_count"`

	// 以下两项由 resolveBirthTime 填写：换算过程，以及排盘用的出生时刻（Year…Minute 已被替换为真太阳时）。
	Solar  *engine.SolarTimeResult `json:"-"`
	Moment engine.BirthMoment      `json:"-"`
}

func parseCalcRequest(c *gin.Context) (*CalcRequest, error) {
	var req CalcRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, fmt.Errorf("请求格式错误: %w", err)
	}
	if err := validateAge(req.Age); err != nil {
		return nil, err
	}
	if req.Gender != "男" && req.Gender != "女" {
		return nil, fmt.Errorf("性别必须是 男 或 女")
	}
	if err := resolveBirthTime(&req); err != nil {
		return nil, err
	}
	return &req, nil
}

// resolveBirthTime 用统一入口 BirthInput.Resolve 换算出生时间，把结果写回请求：
// Year…Minute 改为真太阳时，Moment 供排盘使用，Solar 供前端标注换算过程。
func resolveBirthTime(req *CalcRequest) error {
	b, err := req.BirthInput.Resolve()
	if err != nil {
		return err
	}
	req.Solar = &b.Solar
	req.Moment = b.Moment
	req.Year, req.Month, req.Day, req.Hour, req.Minute = b.Moment.Year, b.Moment.Month, b.Moment.Day, b.Moment.Hour, b.Moment.Minute
	return nil
}

// maxAge 是接口接受的最大岁数。第三方历法库 lunar-go 在年份过大时会在持有全局锁的
// 状态下 panic 且不释放锁，之后所有排盘请求都会永久阻塞，因此必须在信任边界拒绝（L0 §11.6）。
const maxAge = 150

// validateBirthInput 校验公历出生时间：年份 1000–3000、日期真实存在（如拒绝 2 月 31 日）、
// 时 0–23、分 0–59。
func validateBirthInput(year, month, day, hour, minute int) error {
	if year < 1000 || year > 3000 {
		return fmt.Errorf("年份无效(1000-3000)")
	}
	if month < 1 || month > 12 {
		return fmt.Errorf("月份无效(1-12)")
	}
	if day < 1 || day > 31 {
		return fmt.Errorf("日期无效(1-31)")
	}
	if !solarDateExists(year, month, day) {
		return fmt.Errorf("日期不存在(%d-%02d-%02d)", year, month, day)
	}
	if hour < 0 || hour >= 24 {
		return fmt.Errorf("时辰无效(0-23)")
	}
	if minute < 0 || minute > 59 {
		return fmt.Errorf("分钟无效(0-59)")
	}
	return nil
}

// solarDateExists 与第三方历法库 lunar-go 的 NewSolar 判定保持一致：
// 1582 年 10 月 5–14 日不存在（格里历改历），各月天数及闰年规则直接取自库本身，
// 这样通过校验的日期一定不会让库 panic（也不会误拒库认可的儒略历闰日，如 1500-02-29）。
func solarDateExists(year, month, day int) bool {
	if year == 1582 && month == 10 {
		return day >= 1 && !(day > 4 && day < 15) && day <= 31
	}
	return day >= 1 && day <= SolarUtil.GetDaysOfMonth(year, month)
}

// validateAge 校验岁数 0–maxAge（0 表示未填）。
func validateAge(age int) error {
	if age < 0 || age > maxAge {
		return fmt.Errorf("岁数无效(0-%d)", maxAge)
	}
	return nil
}

func generateSessionId() string {
	b := make([]byte, 16)
	if _, err := cryptorand.Read(b); err != nil {
		return fmt.Sprintf("guest_%d", time.Now().UnixNano())
	}
	return fmt.Sprintf("guest_%x", b)
}

func buildQinqiBlock(sizhu engine.SiZhu, req *CalcRequest) map[string]any {
	gender := req.Gender
	chu := engine.ChuKeFromSizhu(sizhu, gender)
	facts := engine.KaokeFacts{
		FatherZodiac: req.FatherZodiac,
		MotherZodiac: req.MotherZodiac,
		Siblings:     req.Siblings,
		Brothers:     req.Brothers,
		ChildZodiac:  req.ChildZodiac,
		ChildSex:     req.ChildSex,
		SpouseZodiac: req.SpouseZodiac,
		FuSang:       req.FuSang,
		MuSang:       req.MuSang,
		BrothersN:    req.BrothersN,
		WifeAlive:    req.WifeAlive,
		SonsN:        req.SonsN,
		DaughtersN:   req.DaughtersN,
		ChildCount:   req.ChildCount,
	}
	hasFacts := facts.FatherZodiac != "" || facts.MotherZodiac != "" || facts.Siblings != nil ||
		len(facts.Brothers) > 0 || facts.ChildZodiac != "" || facts.SpouseZodiac != "" || facts.BrothersN != nil

	fArt := engine.ArticleLite(0)
	if chu.Father != nil {
		fArt = engine.ArticleLite(chu.Father.Number)
	}
	mArt := engine.ArticleLite(0)
	if chu.Mother != nil {
		mArt = engine.ArticleLite(chu.Mother.Number)
	}
	sArt := engine.ArticleLite(0)
	if chu.Spouse != nil {
		sArt = engine.ArticleLite(chu.Spouse.Number)
	}
	sonArt := engine.ArticleLite(0)
	if chu.Son != nil {
		sonArt = engine.ArticleLite(chu.Son.Number)
	}
	dauArt := engine.ArticleLite(0)
	if chu.Daughter != nil {
		dauArt = engine.ArticleLite(chu.Daughter.Number)
	}

	item := func(row *engine.KunjiHit, art *engine.ArticleLiteView) map[string]any {
		if row == nil {
			return nil
		}
		res := map[string]any{
			"number": row.Number,
			"table":  row.TableName,
		}
		if art != nil {
			res["text"] = art.OriginalText
		}
		return res
	}

	qinGua := engine.QinGuaFromSizhu(sizhu, req.Year, gender)
	slim := func(g *engine.PillarGuaItem) map[string]any {
		if g == nil {
			return nil
		}
		return map[string]any{
			"pillar": g.Pillar,
			"gua":    g.FullName,
			"shang":  g.Shang,
			"xia":    g.Xia,
		}
	}

	res := map[string]any{
		"system": "铁板坤集 + 大公开12.1单柱起卦",
		"note":   chu.Note,
		"chuKe": map[string]any{
			"nianZhi":  chu.NianZhi,
			"yueZhi":   chu.YueZhi,
			"riZhi":    chu.RiZhi,
			"shiZhi":   chu.ShiZhi,
			"father":   item(chu.Father, fArt),
			"mother":   item(chu.Mother, mArt),
			"spouse":   item(chu.Spouse, sArt),
			"son":      item(chu.Son, sonArt),
			"daughter": item(chu.Daughter, dauArt),
		},
		"pillarGua": map[string]any{
			"fumu":    slim(qinGua.Fumu),
			"xiongdi": slim(qinGua.Xiongdi),
			"fuqi":    slim(qinGua.Fuqi),
			"zinv":    slim(qinGua.Zinv),
		},
	}
	if hasFacts {
		res["checks"] = engine.VerifyQinFacts(sizhu, gender, facts)
		res["keLock"] = engine.LockKeByKunji(sizhu, gender, facts)
	}
	return res
}

func HandleCalculationResult(c *gin.Context) {
	req, err := parseCalcRequest(c)
	if err != nil {
		if respondRequestBodyTooLarge(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	calcResult := engine.CalculateFullAt(req.Moment, req.Gender)
	qinqi := buildQinqiBlock(calcResult.Sizhu, req)
	liuqinChuKe := engine.LiuqinChuKe(calcResult.Sizhu, req.Year, req.Gender)
	engine.AttachFacts(liuqinChuKe, engine.KaokeFacts{FatherZodiac: req.FatherZodiac, MotherZodiac: req.MotherZodiac, SpouseZodiac: req.SpouseZodiac})
	huangJiKaoKe := engine.HuangJiKaoKeMother(calcResult.Sizhu, req.MotherZodiac)                                                 // 未填母亲生肖时为 nil
	videoMethod := engine.VideoMethod(calcResult.Sizhu, req.VideoBasis)                                                           // 独立流派，未验证
	book19First := engine.Book19FirstNumbers(calcResult.GuaInfo, calcResult.HouTianLines, calcResult.NianYang, req.Gender == "男") // 十九法第一、二法，书例已对拍
	facts := engine.KaokeFacts{
		FatherZodiac: req.FatherZodiac,
		MotherZodiac: req.MotherZodiac,
		Siblings:     req.Siblings,
		Brothers:     req.Brothers,
		ChildZodiac:  req.ChildZodiac,
		ChildSex:     req.ChildSex,
		SpouseZodiac: req.SpouseZodiac,
		FuSang:       req.FuSang,
		MuSang:       req.MuSang,
		BrothersN:    req.BrothersN,
		WifeAlive:    req.WifeAlive,
		SonsN:        req.SonsN,
		DaughtersN:   req.DaughtersN,
		ChildCount:   req.ChildCount,
	}

	tw := engine.AssembleTiaowen(calcResult.Sizhu, &calcResult.GuaInfo, engine.AssemblyExtra{
		Gender:      req.Gender,
		Facts:       facts,
		Age:         req.Age,
		BenMing:     req.BenMing,
		ZhiYun:      calcResult.ZhiYun,
		Moment:      &req.Moment,
		InputYear:   req.Year,
		InputMonth:  req.Month,
		InputDay:    req.Day,
		InputHour:   req.Hour,
		InputMinute: req.Minute,
		LunarMonth:  req.LunarMonth,
		LunarDay:    req.LunarDay,
		IsLeap:      req.IsLeap,
		QueryTime:   req.QueryTime,
		Qinqi:       qinqi,
	})

	hj := engine.CalculateHuangJi(calcResult.Sizhu, req.Age)

	// 1. 同步提前提取上下文参数，坚决杜绝异步协程 Context 逃逸与数据竞争
	var username string
	if claims := optionalClaims(c); claims != nil && claims.Type == "user" {
		username = claims.Username
	}
	sessionId := c.GetHeader("x-session-id")
	if sessionId == "" {
		sessionId = generateSessionId()
	}
	ip := c.ClientIP()
	hash := sha256.Sum256([]byte(ip))
	ipHash := hex.EncodeToString(hash[:8])

	dateStr := fmt.Sprintf("%04d-%02d-%02d", req.Year, req.Month, req.Day)
	timeStr := fmt.Sprintf("%02d:%02d", req.Hour, req.Minute)
	sizhuBytes, _ := json.Marshal(calcResult.Sizhu)
	nosBytes, _ := json.Marshal(map[string]any{
		"mingPan": tw.MingPan.TiaowenNos,
		"liuNian": tw.LiuNian.TiaowenNos,
	})
	resBytes, _ := json.Marshal(map[string]any{
		"year": req.Year, "month": req.Month, "day": req.Day,
		"hour": req.Hour, "minute": req.Minute, "gender": req.Gender,
		"mingPan_count": len(tw.MingPan.TiaowenList),
		"liuNian_count": len(tw.LiuNian.TiaowenList),
	})
	reqGender := req.Gender
	guaName := calcResult.GuaInfo.Name
	ytYao := calcResult.YuanTang.Yao
	yuanHui := hj.Detail.YuanHui

	// 2. 异步持久化存储 (SafeGo 保护，完全基于已解耦的值类型副本)
	if err := SafeGo(func(ctx context.Context) {
		if username != "" {
			if _, err := storage.CreateUserRecord(ctx, storage.NewUserRecord{
				Username: username, BirthDate: dateStr, BirthTime: timeStr, Gender: reqGender,
				Sizhu: string(sizhuBytes), GuaName: guaName, YuanTang: ytYao, HuangJi: yuanHui,
				TiaowenNos: string(nosBytes), ResultJSON: string(resBytes),
			}); err != nil {
				log.Printf("[DB] 保存用户测算记录失败: %v", err)
			}
		} else {
			if err := storage.CreateGuestRecord(ctx, storage.NewGuestRecord{
				SessionID: sessionId, BirthDate: dateStr, BirthTime: timeStr, Gender: reqGender,
				Sizhu: string(sizhuBytes), GuaName: guaName, YuanTang: ytYao, HuangJi: yuanHui,
				TiaowenNos: string(nosBytes), ResultJSON: string(resBytes), IPHash: ipHash,
			}); err != nil {
				log.Printf("[DB] 保存游客测算记录失败: %v", err)
			}
		}
	}); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"success": false, "code": "BACKGROUND_TASK_LIMIT", "error": "后台任务繁忙，请稍后重试"})
		return
	}

	// 同时在顶层与 tiaowen 层提供字段，确保管理后台全步骤推导和用户端无差别解析
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"solarTime":       req.Solar,
			"input":           calcResult.Input,
			"lunar":           calcResult.Lunar,
			"sizhu":           calcResult.Sizhu,
			"baziNums":        calcResult.BaziNums,
			"tianShu":         calcResult.TianShu,
			"diShu":           calcResult.DiShu,
			"tianGua":         calcResult.TianGua,
			"diGua":           calcResult.DiGua,
			"nianYang":        calcResult.NianYang,
			"shiChen":         calcResult.ShiChen,
			"guaInfo":         calcResult.GuaInfo,
			"pillarGua":       calcResult.PillarGua,
			"yuanTang":        calcResult.YuanTang,
			"xianTianLines":   calcResult.XianTianLines,
			"houTianLines":    calcResult.HouTianLines,
			"houTianName":     calcResult.HouTianName,
			"houTianFullName": calcResult.HouTianFullName,
			"huNei":           calcResult.HuNei,
			"huWai":           calcResult.HuWai,
			"huNeiLines":      calcResult.HuNeiLines,
			"huWaiLines":      calcResult.HuWaiLines,
			"huGuaHe":         calcResult.HuGuaHe,
			"shiYing":         calcResult.ShiYing,
			"nayinInfo":       calcResult.NayinInfo,
			"zhiYun":          calcResult.ZhiYun,
			"yaoHours":        calcResult.YaoHours,
			"jiaze":           calcResult.Jiaze,
			"huangJi": gin.H{
				"system":    "皇极易数（独立·太玄）",
				"yuan":      hj.Detail.Yuan,
				"hui":       hj.Detail.Hui,
				"yun":       hj.Detail.Yun,
				"shi":       hj.Detail.Shi,
				"heShu":     hj.Detail.YuanHui,
				"yuanHui":   hj.Detail.YuanHui,
				"yunShiRev": hj.Detail.YunShiRev,
			},
			"huangJiCalc":   hj.Detail.Calc,
			"qinqi":         qinqi,
			"liuqinChuKe":   liuqinChuKe,
			"huangJiKaoKe":  huangJiKaoKe,
			"videoMethod":   videoMethod,
			"book19First":   book19First,
			"zhiNianBranch": engine.ZhiNianBranchStatus(),
			"ming_pan":      tw.MingPan,
			"yuan_flow":     tw.YuanFlow,
			"liu_nian":      tw.LiuNian,
			"liu_nian_14":   tw.LiuNian14,
			"tiaowen": gin.H{
				"ming_pan":     tw.MingPan,
				"yuan_flow":    tw.YuanFlow,
				"liu_nian":     tw.LiuNian,
				"liu_nian_14":  tw.LiuNian14,
				"huangji":      tw.HuangJi,
				"qinqi":        tw.Qinqi,
				"kaoke_8ke":    tw.Kaoke8Ke,
				"zhangchunlai": tw.ZhangChunlai,
				"school_flag":  tw.SchoolFlag,
			},
		},
	})
}

func HandleCalculationFull(c *gin.Context) {
	HandleCalculationResult(c)
}

func HandleHuangJi(c *gin.Context) {
	in := BirthInput{PlaceID: c.Query("placeId"), Timezone: c.Query("timezone")}
	in.Year, _ = strconv.Atoi(c.Query("year"))
	in.Month, _ = strconv.Atoi(c.Query("month"))
	in.Day, _ = strconv.Atoi(c.Query("day"))
	in.Hour, _ = strconv.Atoi(c.Query("hour"))
	in.Minute, _ = strconv.Atoi(c.Query("minute"))
	if v := c.Query("longitude"); v != "" {
		lon, err := strconv.ParseFloat(v, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "经度必须是数字"})
			return
		}
		in.Longitude = &lon
	}
	gender := c.DefaultQuery("gender", "男")
	age, _ := strconv.Atoi(c.DefaultQuery("age", "0"))

	if in.Year < 1000 || in.Month < 1 || in.Day < 1 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "缺少公历年月日参数"})
		return
	}
	if err := validateAge(age); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	if gender != "男" && gender != "女" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "性别必须是 男 或 女"})
		return
	}
	b, err := in.Resolve()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	calc := engine.CalculateFullAt(b.Moment, gender)
	res := engine.CalculateHuangJi(calc.Sizhu, age)
	c.JSON(http.StatusOK, res)
}

type CalibrateReq struct {
	BirthInput          // 出生时间与出生地（与排盘接口同一入口，见 birth.go）
	Gender       string `json:"gender"`
	FatherZodiac string `json:"fatherZodiac"`
	MotherZodiac string `json:"motherZodiac"`
	SpouseZodiac string `json:"spouseZodiac"`
	Siblings     *int   `json:"siblings"`
	// BirthTime 是旧版请求格式：整段出生时间放在子对象里。只在顶层年份为空时整体采用，
	// 不再按字段逐个判断“是否为 0”（0 点、0 分是合法值，不能当成缺失）。
	BirthTime *struct {
		Year   int `json:"year"`
		Month  int `json:"month"`
		Day    int `json:"day"`
		Hour   int `json:"hour"`
		Minute int `json:"minute"`
	} `json:"birthTime"`
}

// optionalClaims 读取请求里可选的登录身份：带有效 Bearer 令牌返回其声明，否则返回 nil（按游客处理）。
// 用于公开路由（排盘、考刻）：未登录不拒绝，只是不记到个人名下。
func optionalClaims(c *gin.Context) *storage.CustomClaims {
	token := c.GetHeader("Authorization")
	if !strings.HasPrefix(token, "Bearer ") {
		return nil
	}
	claims, err := storage.VerifyToken(token[7:])
	if err != nil {
		return nil
	}
	return claims
}

func HandleCalibrate(c *gin.Context) {
	var req CalibrateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		if respondRequestBodyTooLarge(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	if req.Year == 0 && req.BirthTime != nil {
		req.Year, req.Month, req.Day = req.BirthTime.Year, req.BirthTime.Month, req.BirthTime.Day
		req.Hour, req.Minute = req.BirthTime.Hour, req.BirthTime.Minute
	}
	if req.Gender == "" {
		req.Gender = "男"
	}
	if req.Year < 1000 || req.Month < 1 || req.Day < 1 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "缺少出生时间"})
		return
	}
	if req.Gender != "男" && req.Gender != "女" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "性别必须是 男 或 女"})
		return
	}
	birth, err := req.BirthInput.Resolve()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	clock := req.BirthInput // 用户填写的钟表时间与出生地，考刻记录按它保存
	calc := engine.CalculateFullAt(birth.Moment, req.Gender)
	facts := engine.KaokeFacts{
		FatherZodiac: req.FatherZodiac,
		MotherZodiac: req.MotherZodiac,
		Siblings:     req.Siblings,
		SpouseZodiac: req.SpouseZodiac,
	}
	res := engine.CalibrateHuangJiAdjust(calc.Sizhu, req.Gender, facts)

	// 保存到 calibration_records
	userId := "guest"
	if claims := optionalClaims(c); claims != nil {
		userId = claims.Username
	}
	ptJson, _ := json.Marshal(map[string]any{
		"year":      clock.Year,
		"month":     clock.Month,
		"day":       clock.Day,
		"hour":      clock.Hour,
		"minute":    clock.Minute,
		"placeId":   clock.PlaceID,
		"solarTime": birth.Solar.SolarTime, // 换算出的真太阳时（无出生地时等于钟表时间）
	})
	adjVal := 0.0
	if a, ok := res.AdjustValue.(float64); ok {
		adjVal = a
	} else if a, ok := res.AdjustValue.(int); ok {
		adjVal = float64(a)
	}
	confVal := float64(res.Confidence)

	if err := SafeGo(func(ctx context.Context) {
		if err := storage.CreateCalibrationRecord(ctx, storage.NewCalibrationRecord{
			UserID: userId, PreciseTime: string(ptJson), AdjustValue: adjVal, Confidence: confVal,
			CreatedAt: time.Now().UTC().Format("2006-01-02T15:04:05.000Z"),
		}); err != nil {
			log.Printf("[DB] 保存考刻记录失败: %v", err)
		}
	}); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"success": false, "code": "BACKGROUND_TASK_LIMIT", "error": "后台任务繁忙，请稍后重试"})
		return
	}

	c.JSON(http.StatusOK, calibrateResponse{CalibrateResult: res, SolarTime: birth.Solar})
}

// calibrateResponse 在考刻结果之外带上真太阳时换算过程，前端用同一张卡片标注（与排盘页一致）。
type calibrateResponse struct {
	engine.CalibrateResult
	SolarTime engine.SolarTimeResult `json:"solarTime"`
}

func HandleKunjiTables(c *gin.Context) {
	tables := engine.GetKunjiTables()
	if tables == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "坤集数据未加载"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "tables": tables})
}

func HandleKunjiTableByName(c *gin.Context) {
	name := c.Param("name")
	table := engine.GetKunjiTable(name)
	if table == nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "未找到表: " + name})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "table": table})
}

func HandleKunjiLookup(c *gin.Context) {
	table := c.Query("table")
	key := c.Query("key")
	exact := c.Query("exact") == "true"
	if table == "" || key == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "table and key are required"})
		return
	}
	hit := engine.KunjiLookup(table, key, exact)
	if hit == nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "未找到匹配条文"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": hit})
}

// HandleEventBlocks 列出已验证的“事件×岁”块。
func HandleEventBlocks(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"success": true, "data": engine.EventBlocks()})
}

// HandleEventAgeLookup 按事件键与岁数查条文（考证用：事实 → 条文）。
func HandleEventAgeLookup(c *gin.Context) {
	key := c.Query("key")
	age, err := strconv.Atoi(c.Query("age"))
	if key == "" || err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "key 与 age（整数）必填"})
		return
	}
	res, lerr := engine.EventAgeLookup(key, age)
	if lerr != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": lerr.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": res})
}

func HandleGetTiaowen(c *gin.Context) {
	noStr := c.Param("no")
	no, err := strconv.Atoi(noStr)
	if err != nil || no < 1001 || no > 13000 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "无效条文号(1001-13000)"})
		return
	}
	art, ok := storage.GetArticleFromCache(no)
	if !ok || art == nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "error": "条文不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": art})
}

// maxPublicPageSize 是公开条文列表接口单页上限。
const maxPublicPageSize = 500

func HandleGetTiaowenList(c *gin.Context) {
	category := c.Query("category")
	limit := 30
	if l, err := strconv.Atoi(c.Query("limit")); err == nil && l > 0 {
		limit = min(l, maxPublicPageSize) // 公开接口：一次不许拉走整库 12000 条
	}
	offset := 0
	if o, err := strconv.Atoi(c.Query("offset")); err == nil && o >= 0 {
		offset = o
	}

	list := storage.FilterArticles(category)
	total := len(list)
	if offset >= total {
		c.JSON(http.StatusOK, gin.H{"success": true, "count": 0, "total": total, "data": []storage.Article{}})
		return
	}
	end := offset + limit
	if end > total {
		end = total
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"count":   end - offset,
		"total":   total,
		"data":    list[offset:end],
	})
}

func HandleGetRuleByKey(c *gin.Context) {
	key := c.Param("key")
	rule, ok := storage.GetRuleFromCache(key)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "error": "规则不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": rule})
}

func HandleConfig(c *gin.Context) {
	ruleCount := storage.GetRuleCount()
	artCount := storage.GetArticleCount()
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"version":      "2.0.0-Go",
			"system":       "铁板神数（纯Go高性能无Python版）",
			"rulesLoaded":  ruleCount,
			"tiaowenCount": artCount,
			"uptime":       time.Now().Format(time.RFC3339),
		},
	})
}

func HandleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now().Unix(),
		"service":   "tbgo",
	})
}
