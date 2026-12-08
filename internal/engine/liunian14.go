package engine

import (
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/6tail/lunar-go/calendar"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
	"tbgo/internal/storage"
)

var NAYIN_WUXING = map[string]string{
	"甲子": "金", "乙丑": "金", "丙寅": "火", "丁卯": "火", "戊辰": "木", "己巳": "木",
	"庚午": "土", "辛未": "土", "壬申": "金", "癸酉": "金", "甲戌": "火", "乙亥": "火",
	"丙子": "水", "丁丑": "水", "戊寅": "土", "己卯": "土", "庚辰": "金", "辛巳": "金",
	"壬午": "木", "癸未": "木", "甲申": "水", "乙酉": "水", "丙戌": "土", "丁亥": "土",
	"戊子": "火", "己丑": "火", "庚寅": "木", "辛卯": "木", "壬辰": "水", "癸巳": "水",
	"甲午": "金", "乙未": "金", "丙申": "火", "丁酉": "火", "戊戌": "木", "己亥": "木",
	"庚子": "土", "辛丑": "土", "壬寅": "金", "癸卯": "金", "甲辰": "火", "乙巳": "火",
	"丙午": "水", "丁未": "水", "戊申": "土", "己酉": "土", "庚戌": "金", "辛亥": "金",
	"壬子": "木", "癸丑": "木", "甲寅": "水", "乙卯": "水", "丙辰": "土", "丁巳": "土",
	"戊午": "火", "己未": "火", "庚申": "木", "辛酉": "木", "壬戌": "水", "癸亥": "水",
}

var TIANGAN_14 = []string{"甲", "乙", "丙", "丁", "戊", "己", "庚", "辛", "壬", "癸"}
var DIZHI_14 = []string{"子", "丑", "寅", "卯", "辰", "巳", "午", "未", "申", "酉", "戌", "亥"}

type Tables14 struct {
	MonthVal     map[string]int
	TimeVal      map[string]int
	CongToTone   map[int]map[string]string
	ToneVal      map[string]int
	DaynayinGan  map[string]map[string]int
	TimenayinVal map[string]int
	Rule14_7     [][3]string
	Hexagram     map[string]string
	LiunianStart map[string]int
	LiunianSeq   map[string][]string
	Marker       map[string]string
	Letter       map[string]string
	ByLetter     map[string][3]int // base, add, corr
	ByCorrection map[string][2]int // base, add
}

// tables14Dir 是十四表 CSV 目录，默认 ./database/liunian_14biao。服务启动时由 SetTables14Dir
// 按 DB_DIR 设定（须在首次计算之前调用，GetTables14 只加载一次）。
var tables14Dir = filepath.Join(".", "database", "liunian_14biao")

// SetTables14Dir 设置十四表 CSV 目录；只应在启动阶段、首次 GetTables14 之前调用。
func SetTables14Dir(dir string) { tables14Dir = dir }

var (
	tables14Once sync.Once
	tables14Inst *Tables14
	tables14Err  error
)

func decodeCSV(dir, filename string) [][]string {
	p := filepath.Join(dir, filename)
	data, err := os.ReadFile(p)
	if err != nil {
		return nil
	}
	// Strip UTF-8 BOM if present
	if len(data) >= 3 && data[0] == 0xef && data[1] == 0xbb && data[2] == 0xbf {
		data = data[3:]
	}
	if !utf8.Valid(data) {
		reader := transform.NewReader(bytes.NewReader(data), simplifiedchinese.GB18030.NewDecoder())
		decBytes, decErr := io.ReadAll(reader)
		if decErr == nil {
			data = decBytes
		}
	}
	r := csv.NewReader(bytes.NewReader(data))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	records, _ := r.ReadAll()
	for i := range records {
		for j := range records[i] {
			records[i][j] = strings.TrimSpace(records[i][j])
		}
	}
	return records
}

func parseRowsWithHeader(records [][]string) []map[string]string {
	if len(records) < 2 {
		return nil
	}
	header := records[0]
	var res []map[string]string
	for i := 1; i < len(records); i++ {
		row := records[i]
		if len(row) != len(header) {
			continue
		}
		m := make(map[string]string)
		for j, h := range header {
			m[h] = row[j]
		}
		res = append(res, m)
	}
	return res
}

// Expected14Hashes 十四表 CSV 资产 SHA-256 防篡改权威基线
var Expected14Hashes = map[string]string{
	"14-1.csv":    "44AE0768CD520BF301EE0B88E0EDD6DFFA19113EEB7805D91859C9C07EDBFB0D",
	"14-2.csv":    "FCE2AA70C02990A54001796E76D4DE65A83477502484E6E2713600B82F22F521",
	"14-3.csv":    "0FC1E8990FD579C14EA7AB65CB8A6E5D5A49F78ABBF32AAEFE8CDFDBEDC201A3",
	"14-4.csv":    "DBFA7CF051218440A9F08B16310BD63217B32624102BFA4E6BAF5AD6050A9074",
	"14-5.csv":    "DC2A5E9462C521DB5333380569A8877839194FEDB5E946696AE3BCD9649EAB7D",
	"14-6.csv":    "D9A1D9361DE5A428368D2EDC5B4B25BA1F283555E158F221CAFE82FAB429FA59",
	"14-7.csv":    "5EEF936D01DE3699D2EE615C20541825CEA7B4E37A9044DEE7F43411EEEFE6FE",
	"14-8.csv":    "BF3D889FF448C3830C22C7A253926D6600B2D4EF54F42D8E18D2DF194B079D0A",
	"14-9.csv":    "D4AB40FF3E5DC0139E22BBCCA65F22F21D4264254755290F2EB1ABA213DEF9AB",
	"14-10.csv":   "212691B546A7D42C083741B198271FB559BB9C87E95E7059C69E41536F647E3C",
	"14-11-1.csv": "67817823F298A8A0BC7271D6FE668110DEE0685E5BC8DA08FCC5145ACB84882A",
	"14-11-2.csv": "C82A68E73DD7DA226F4A29F3F2998AB87D3C287FC5C3E900F009D7122F702FC4",
	"14-12.csv":   "7D99FDD6151F9715AAEE0F9B8E8253D1454846889116F90D3AB3F70BC6BEF969",
	"14-13.csv":   "C6C4D5B97784BEC916B38955328ABCC1F65DAA48BC83D113F0B2616E16FBD69E",
	"14-14.csv":   "F37AADAE8318CB3A5EE8A1C16CF95A1A03669D1DEC1931645F9CEE1D08DBB6EF",
}

// VerifyTables14Hashes 校验十四表 CSV 文件的 SHA-256 完整性与防篡改
func VerifyTables14Hashes(dir string) error {
	for name, expHash := range Expected14Hashes {
		p := filepath.Join(dir, name)
		data, err := os.ReadFile(p)
		if err != nil {
			return fmt.Errorf("读取十四表文件 %s 失败: %w", name, err)
		}
		sum := sha256.Sum256(data)
		actual := strings.ToUpper(hex.EncodeToString(sum[:]))
		if actual != expHash {
			return fmt.Errorf("十四表文件 %s SHA-256 校验不匹配: 期望 %s, 实际 %s", name, expHash, actual)
		}
	}
	return nil
}

func GetTables14(dir string) (*Tables14, error) {
	tables14Once.Do(func() {
		if err := VerifyTables14Hashes(dir); err != nil {
			tables14Err = err
			return
		}
		t := &Tables14{
			MonthVal:     make(map[string]int),
			TimeVal:      make(map[string]int),
			CongToTone:   make(map[int]map[string]string),
			ToneVal:      make(map[string]int),
			DaynayinGan:  make(map[string]map[string]int),
			TimenayinVal: make(map[string]int),
			Hexagram:     make(map[string]string),
			LiunianStart: make(map[string]int),
			LiunianSeq:   make(map[string][]string),
			Marker:       make(map[string]string),
			Letter:       make(map[string]string),
			ByLetter:     make(map[string][3]int),
			ByCorrection: make(map[string][2]int),
		}

		// 14-1
		for _, r := range parseRowsWithHeader(decodeCSV(dir, "14-1.csv")) {
			v, _ := strconv.Atoi(r["数值"])
			t.MonthVal[r["农历月份"]] = v
		}

		// 14-2
		for _, r := range parseRowsWithHeader(decodeCSV(dir, "14-2.csv")) {
			v, _ := strconv.Atoi(r["时支"])
			t.TimeVal[r["时支"]] = v
		}

		// 14-3
		for _, r := range parseRowsWithHeader(decodeCSV(dir, "14-3.csv")) {
			d := map[string]string{
				"甲己": r["甲己"], "乙庚": r["乙庚"],
				"丙辛": r["丙辛"], "丁壬": r["丁壬"], "戊癸": r["戊癸"],
			}
			parts := strings.Split(r["先天命数"], "|")
			for _, p := range parts {
				n, _ := strconv.Atoi(strings.TrimSpace(p))
				if n > 0 {
					t.CongToTone[n] = d
				}
			}
		}

		// 14-4
		for _, r := range parseRowsWithHeader(decodeCSV(dir, "14-4.csv")) {
			v, _ := strconv.Atoi(r["数值"])
			t.ToneVal[r["五音"]] = v
		}

		// 14-5
		for _, r := range parseRowsWithHeader(decodeCSV(dir, "14-5.csv")) {
			m := make(map[string]int)
			for _, g := range TIANGAN_14 {
				v, _ := strconv.Atoi(r[g])
				m[g] = v
			}
			t.DaynayinGan[r["日柱纳音"]] = m
		}

		// 14-6
		for _, r := range parseRowsWithHeader(decodeCSV(dir, "14-6.csv")) {
			v, _ := strconv.Atoi(r["数值"])
			t.TimenayinVal[r["时柱纳音"]] = v
		}

		// 14-7
		for _, r := range parseRowsWithHeader(decodeCSV(dir, "14-7.csv")) {
			t.Rule14_7 = append(t.Rule14_7, [3]string{r["组别"], r["和值条件"], r["刻别"]})
		}

		// 14-9
		raw14_9 := decodeCSV(dir, "14-9.csv")
		for _, row := range raw14_9 {
			if len(row) >= 3 {
				t.Hexagram[fmt.Sprintf("%s_%s", row[0], row[1])] = row[2]
			}
		}

		// 14-11-1
		for _, r := range parseRowsWithHeader(decodeCSV(dir, "14-11-1.csv")) {
			v, _ := strconv.Atoi(r["起始数"])
			t.LiunianStart[fmt.Sprintf("%s_%s", r["年支组"], r["性别"])] = v
		}

		// 14-11-2
		for _, r := range parseRowsWithHeader(decodeCSV(dir, "14-11-2.csv")) {
			n, _ := strconv.Atoi(r["先天命数"])
			var seq []string
			for i := 1; i <= 12; i++ {
				seq = append(seq, r[strconv.Itoa(i)])
			}
			t.LiunianSeq[fmt.Sprintf("%d_%s", n, r["天干"])] = seq
		}

		// 14-12
		for _, r := range parseRowsWithHeader(decodeCSV(dir, "14-12.csv")) {
			n, _ := strconv.Atoi(r["后天命数"])
			t.Marker[fmt.Sprintf("%s_%d", r["流年地支"], n)] = r["流年标记"]
		}

		// 14-13
		for _, r := range parseRowsWithHeader(decodeCSV(dir, "14-13.csv")) {
			k := fmt.Sprintf("%s_%s_%s_%s", r["考刻"], r["日命数加时运数的奇偶性"], r["流年天四声"], r["流年标记"])
			t.Letter[k] = r["流年字母"]
		}

		// 14-14
		for _, r := range parseRowsWithHeader(decodeCSV(dir, "14-14.csv")) {
			let := r["流年字母"]
			age, _ := strconv.Atoi(r["流年岁数"])
			base, _ := strconv.Atoi(r["基数"])
			add, _ := strconv.Atoi(r["加数"])
			corr, _ := strconv.Atoi(r["条文校正数"])
			t.ByLetter[fmt.Sprintf("%s_%d", let, age)] = [3]int{base, add, corr}
			t.ByCorrection[fmt.Sprintf("%d_%d", corr, age)] = [2]int{base, add}
		}

		tables14Inst = t
	})
	return tables14Inst, tables14Err
}

func GanGroup14(gan string) string {
	for i, g := range TIANGAN_14 {
		if g == gan {
			return []string{"甲己", "乙庚", "丙辛", "丁壬", "戊癸"}[i%5]
		}
	}
	return "甲己"
}

func ZhiGroup14(zhi string) string {
	if strings.Contains("寅午戌", zhi) {
		return "寅午戌"
	}
	if strings.Contains("申子辰", zhi) {
		return "申子辰"
	}
	if strings.Contains("巳酉丑", zhi) {
		return "巳酉丑"
	}
	return "亥卯未"
}

func IsYangYear14(yearGan string) bool {
	return strings.Contains("甲丙戊庚壬", yearGan)
}

func CalcCorrection14(corr, age int) int {
	if corr == 0 {
		return 0
	}
	n := corr
	if (age >= 1 && age <= 10) || (age >= 81 && age <= 108) {
		n += 2
		if n > 6 {
			n -= 6
		}
	} else {
		n += 3
		if n > 20 {
			n -= 20
		}
	}
	return n
}

type LiuNian14YearItem struct {
	Age          int    `json:"age"`
	Gz           string `json:"gz"`
	Sound        string `json:"sound"`
	Marker       string `json:"marker"`
	Letter       string `json:"letter"`
	Corr         int    `json:"corr"`
	Corr2        int    `json:"corr2"`
	Formula      string `json:"formula"`
	N0           string `json:"n0"`
	N1           string `json:"n1"`
	TiaowenNo    int    `json:"tiaowen_no,omitempty"`
	AgeCheck     string `json:"age_check,omitempty"` // 条文年龄标签核对：吻合/差一岁/不吻合/无标签
	OriginalText string `json:"original_text,omitempty"`
	Text0        string `json:"text0,omitempty"`
	Text1        string `json:"text1,omitempty"`
}

type LiuNian14Result struct {
	Ok              bool                `json:"ok"`
	Error           string              `json:"error,omitempty"`
	System          string              `json:"system"`
	Bazi            []string            `json:"bazi"`
	Gender          string              `json:"gender"`
	LunarMonth      int                 `json:"lunar_month"`
	LunarDay        int                 `json:"lunar_day"`
	IsLeap          bool                `json:"is_leap"`
	QueryTimePillar string              `json:"query_time_pillar"`
	QuerySource     string              `json:"query_source"`
	CongNum         int                 `json:"cong_num"`
	Tone            string              `json:"tone"`
	ToneNum         int                 `json:"tone_num"`
	DayLife         int                 `json:"day_life"`
	TimeLuck        int                 `json:"time_luck"`
	SumVal          int                 `json:"sum_val"`
	Grp             string              `json:"grp"`
	MomentCn        string              `json:"moment_cn"`
	MainNum         int                 `json:"main_num"`
	HexName         string              `json:"hex_name"`
	PnSum           int                 `json:"pn_sum"`
	PnNum           int                 `json:"pn_num"`
	Start           int                 `json:"start"`
	Years           []LiuNian14YearItem `json:"years"`
	AgeStat         map[string]int      `json:"age_stat,omitempty"` // 各 AgeCheck 结果的年数
	Current         *LiuNian14YearItem  `json:"current,omitempty"`
	TiaowenNos      []int               `json:"tiaowen_nos"`
	TiaowenList     []map[string]any    `json:"tiaowen_list"`
	Note            string              `json:"note"`
	Annotate        any                 `json:"annotate,omitempty"`
	QueryWarning    string              `json:"query_warning,omitempty"`
	ConflictCount   int                 `json:"conflict_count"`
	BenMing14_10    any                 `json:"benming_14_10,omitempty"`
}

func ComputeLiuNian14(sizhu SiZhu, gender string, inputYear, inputMonth, inputDay, inputHour, inputMinute int, lunarMonth, lunarDay int, isLeap bool, queryTime string, kaokeFacts KaokeFacts, age int) LiuNian14Result {
	tables, err := GetTables14(tables14Dir)
	if err != nil {
		return LiuNian14Result{Ok: false, Error: fmt.Sprintf("十四表初始化失败: %v", err)}
	}
	if gender != "女" {
		gender = "男"
	}

	pillars := []string{
		sizhu.Nian.Gan + sizhu.Nian.Zhi,
		sizhu.Yue.Gan + sizhu.Yue.Zhi,
		sizhu.Ri.Gan + sizhu.Ri.Zhi,
		sizhu.Shi.Gan + sizhu.Shi.Zhi,
	}

	yGan, yZhi := SplitGz(pillars[0])
	_, dZhi := SplitGz(pillars[2])
	_ = dZhi
	_, tZhi := SplitGz(pillars[3])

	qGz := pillars[3]
	qSource := "出生时柱(近似)"
	if queryTime != "" && len([]rune(queryTime)) == 2 {
		qGz = queryTime
		qSource = "求测时柱"
	}

	if lunarMonth == 0 || lunarDay == 0 {
		if inputYear > 0 {
			sol := calendar.NewSolar(inputYear, inputMonth, inputDay, inputHour, inputMinute, 0)
			lun := sol.GetLunar()
			lm := lun.GetMonth()
			if lm < 0 {
				isLeap = true
				lunarMonth = -lm
			} else {
				isLeap = false
				lunarMonth = lm
			}
			lunarDay = lun.GetDay()
		}
	}

	// Step 1 先天命数
	calcMonth := lunarMonth
	if isLeap {
		calcMonth++
	}
	if calcMonth > 12 {
		calcMonth = 1
	}
	mVal := tables.MonthVal[strconv.Itoa(calcMonth)]
	if mVal == 0 {
		mVal = calcMonth
	}
	tVal := tables.TimeVal[tZhi]
	congNum := mVal + 3 - tVal
	if congNum <= 0 {
		congNum += 12
	}

	// Step 2 五音命数
	gg := GanGroup14(yGan)
	tone := "宫"
	if m, ok := tables.CongToTone[congNum]; ok {
		if val, exists := m[gg]; exists {
			tone = val
		}
	}
	toneNum := tables.ToneVal[tone]
	if toneNum == 0 {
		toneNum = 5
	}

	// Step 3 日命数 & 时运数
	dayN := NAYIN_WUXING[pillars[2]]
	if dayN == "" {
		dayN = "金"
	}
	qGan, _ := SplitGz(qGz)
	dayLife := 0
	if m, ok := tables.DaynayinGan[dayN]; ok {
		dayLife = m[qGan]
	}
	timeN := NAYIN_WUXING[qGz]
	if timeN == "" {
		timeN = "金"
	}
	timeLuck := tables.TimenayinVal[timeN]

	// Step 4 考刻（初刻/正刻）
	sumVal := dayLife + timeLuck
	isMale := gender == "男"
	grp := "阴男阳女"
	if isMale == IsYangYear14(yGan) {
		grp = "阳男阴女"
	}
	cond := "<=6"
	if sumVal > 6 {
		cond = ">6"
	}
	momentCn := "正刻"
	for _, r := range tables.Rule14_7 {
		if r[0] == grp && r[1] == cond {
			momentCn = r[2]
			break
		}
	}

	// Step 5 本命数
	baseVal := toneNum*5 + dayLife + timeLuck
	fact := baseVal - 6
	if sumVal <= 6 {
		fact = baseVal - 1
	}
	mainNum := fact*30 + lunarDay

	// Step 6 十二辟卦
	hexName := tables.Hexagram[fmt.Sprintf("%s_%d", momentCn, mainNum)]

	// Step 7 后天命数
	pnSum := congNum + mainNum
	pnNum := pnSum % 8
	if pnNum == 0 {
		pnNum = 8
	}

	// Step 8 流年（1-100 岁）
	start := tables.LiunianStart[fmt.Sprintf("%s_%s", ZhiGroup14(yZhi), gender)]
	rawSeq := tables.LiunianSeq[fmt.Sprintf("%d_%s", congNum, yGan)]
	finalSeq := make([]string, 12)
	for i := range finalSeq {
		finalSeq[i] = "?"
	}
	if start != 0 && len(rawSeq) >= 12 {
		off := (13 - start) % 12
		for i := 0; i < 12; i++ {
			finalSeq[i] = rawSeq[(i+off)%12]
		}
	}

	stTg := 0
	for i, g := range TIANGAN_14 {
		if g == yGan {
			stTg = i
			break
		}
	}
	stDz := 0
	for i, z := range DIZHI_14 {
		if z == yZhi {
			stDz = i
			break
		}
	}

	var years []LiuNian14YearItem
	for a := 1; a <= 100; a++ {
		curTg := TIANGAN_14[(stTg+a-1)%10]
		curDz := DIZHI_14[(stDz+a-1)%12]
		sound := "?"
		if finalSeq[0] != "?" {
			sound = finalSeq[(a-1)%12]
		}
		marker := tables.Marker[fmt.Sprintf("%s_%d", curDz, pnNum)]
		if marker == "" {
			marker = "?"
		}
		parity := "偶数"
		if a%2 != 0 {
			parity = "奇数"
		}
		letter := tables.Letter[fmt.Sprintf("%s_%s_%s_%s", momentCn, parity, sound, marker)]
		if letter == "" {
			letter = "?"
		}

		base, add, corr := 0, 0, 0
		origFortune, corr2, newFortune, formula := "", 0, "", ""
		letKey := fmt.Sprintf("%s_%d", letter, a)
		if letter != "?" {
			if v, ok := tables.ByLetter[letKey]; ok {
				base, add, corr = v[0], v[1], v[2]
				formula = fmt.Sprintf("%d+%d", base, add)
				origFortune = strconv.Itoa(base + add)
				corr2 = CalcCorrection14(corr, a)
				corrKey := fmt.Sprintf("%d_%d", corr2, a)
				if corr2 > 0 {
					if nv, nok := tables.ByCorrection[corrKey]; nok {
						newFortune = strconv.Itoa(nv[0] + nv[1])
					}
				}
			}
		}

		finalNo := 0
		if newFortune != "" {
			finalNo, _ = strconv.Atoi(newFortune)
		}
		if finalNo == 0 && origFortune != "" {
			finalNo, _ = strconv.Atoi(origFortune)
		}

		origArt, _ := storage.GetArticleFromCache(base + add)
		newArt, _ := storage.GetArticleFromCache(finalNo)

		text0 := ""
		if origArt != nil {
			text0 = origArt.OriginalText
		}
		text1 := ""
		if newArt != nil && newFortune != "" {
			text1 = newArt.OriginalText
		}
		mainText := text1
		if mainText == "" {
			mainText = text0
		}

		years = append(years, LiuNian14YearItem{
			Age:          a,
			Gz:           curTg + curDz,
			Sound:        sound,
			Marker:       marker,
			Letter:       letter,
			Corr:         corr,
			Corr2:        corr2,
			Formula:      formula,
			N0:           origFortune,
			N1:           newFortune,
			TiaowenNo:    finalNo,
			AgeCheck:     AgeTagCheck(finalNo, a),
			OriginalText: mainText,
			Text0:        text0,
			Text1:        text1,
		})
	}

	ageStat := map[string]int{}
	for _, y := range years {
		ageStat[y.AgeCheck]++
	}

	var curYear *LiuNian14YearItem
	if age > 0 && age <= len(years) {
		curYear = &years[age-1]
	}

	var tiaowenNos []int
	var tiaowenList []map[string]any
	if curYear != nil && curYear.TiaowenNo > 0 {
		tiaowenNos = append(tiaowenNos, curYear.TiaowenNo)
		tiaowenList = append(tiaowenList, map[string]any{
			"tiaowen_no":    curYear.TiaowenNo,
			"original_text": curYear.OriginalText,
			"hj_role":       fmt.Sprintf("%d岁 %s 校正后", curYear.Age, curYear.Gz),
		})
	}

	qWarning := ""
	if queryTime == "" {
		qWarning = "缺求测时柱：日命/时运回退出生时柱，考刻可能从初刻变正刻（1924 无己巳即此）。农历月日+求测时柱应填。"
	}

	return LiuNian14Result{
		Ok:              true,
		System:          "十四表流年（陈抟秘旨/xaminxan · 独立标注，不混坤集）",
		Bazi:            pillars,
		Gender:          gender,
		LunarMonth:      lunarMonth,
		LunarDay:        lunarDay,
		IsLeap:          isLeap,
		QueryTimePillar: qGz,
		QuerySource:     qSource,
		CongNum:         congNum,
		Tone:            tone,
		ToneNum:         toneNum,
		DayLife:         dayLife,
		TimeLuck:        timeLuck,
		SumVal:          sumVal,
		Grp:             grp,
		MomentCn:        momentCn,
		MainNum:         mainNum,
		HexName:         hexName,
		PnSum:           pnSum,
		PnNum:           pnNum,
		Start:           start,
		Years:           years,
		AgeStat:         ageStat,
		Current:         curYear,
		TiaowenNos:      tiaowenNos,
		TiaowenList:     tiaowenList,
		Note:            "跨传承：先天命数→天四声→字母→14-14 基数+加数。不是大公开坤集岁流度。",
		QueryWarning:    qWarning,
		BenMing14_10: map[string]any{
			"system: ": "十四表本命（14-10 独立栏）",
			"main_num": mainNum,
			"hex_name": hexName,
			"note":     "skillpack 写明 14-10 性格/财运分支在参考实现未生效。本栏只出本命数+辟卦，不编假条文。",
		},
	}
}
