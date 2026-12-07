package engine

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"tbgo/internal/storage"
)

var ZodiacList = []string{"子", "丑", "寅", "卯", "辰", "巳", "午", "未", "申", "酉", "戌", "亥"}

var animalToZhi = map[string]string{
	"鼠": "子", "牛": "丑", "虎": "寅", "兔": "卯", "龙": "辰", "蛇": "巳",
	"马": "午", "羊": "未", "猴": "申", "鸡": "酉", "狗": "戌", "猪": "亥",
}

var zhiToAnimal = map[string]string{
	"子": "鼠", "丑": "牛", "寅": "虎", "卯": "兔", "辰": "龙", "巳": "蛇",
	"午": "马", "未": "羊", "申": "猴", "酉": "鸡", "戌": "狗", "亥": "猪",
}

type KunjiTableRaw struct {
	Id   int             `json:"id"`
	Name string          `json:"name"`
	Use  string          `json:"use"`
	Rows [][]interface{} `json:"rows"`
}

type KunjiData struct {
	CodeMap map[string]int  `json:"code_map"`
	Version string          `json:"version"`
	Tables  []KunjiTableRaw `json:"tables"`
}

type KunjiHit struct {
	TableId   int    `json:"tableId"`
	TableName string `json:"tableName"`
	Key       string `json:"key"`
	Password  string `json:"password"`
	Number    int    `json:"number"`
	Note      string `json:"note"`
}

type KunjiRowView struct {
	Key      string `json:"key"`
	Password string `json:"password"`
	Number   int    `json:"number"`
	Note     string `json:"note"`
}

type KunjiTableView struct {
	Id   int            `json:"id"`
	Name string         `json:"name"`
	Use  string         `json:"use"`
	Rows []KunjiRowView `json:"rows"`
}

type KunjiTableSummary struct {
	Id       int    `json:"id"`
	Name     string `json:"name"`
	Use      string `json:"use"`
	RowCount int    `json:"rowCount"`
}

var (
	kunjiCacheOnce sync.Once
	cachedKunji    *KunjiData
)

func GetKunjiData() *KunjiData {
	if cachedKunji != nil {
		return cachedKunji
	}
	kunjiCacheOnce.Do(func() {
		rule, ok := storage.GetRuleFromCache("kunji_codes")
		if !ok || rule.RuleDataRaw == "" {
			return
		}
		var kd KunjiData
		if err := json.Unmarshal([]byte(rule.RuleDataRaw), &kd); err == nil {
			withKunjiExtras(&kd)
			cachedKunji = &kd
		}
	})
	return cachedKunji
}

func NormalizeZodiac(v string) string {
	s := strings.TrimSpace(v)
	if s == "" {
		return ""
	}
	for _, z := range ZodiacList {
		if z == s {
			return s
		}
	}
	if z, ok := animalToZhi[s]; ok {
		return z
	}
	return s
}

func ZodiacToAnimal(zhi string) string {
	if a, ok := zhiToAnimal[zhi]; ok {
		return a
	}
	return zhi
}

func KunjiLookup(tableName, key string, exact bool) *KunjiHit {
	data := GetKunjiData()
	if data == nil {
		return nil
	}
	zhi := NormalizeZodiac(key)
	isDigit, _ := regexp.MatchString(`^\d+$`, key)
	keyStr := key
	if zhi != "" && !isDigit {
		for _, z := range ZodiacList {
			if z == zhi {
				keyStr = zhi
				break
			}
		}
	}

	parseRow := func(t *KunjiTableRaw, r []interface{}) *KunjiHit {
		if len(r) < 3 {
			return nil
		}
		kStr := fmt.Sprintf("%v", r[0])
		if kStr != keyStr {
			return nil
		}
		num := 0
		switch val := r[2].(type) {
		case float64:
			num = int(val)
		case int:
			num = val
		case string:
			num, _ = strconv.Atoi(val)
		}
		if num == 0 {
			return nil
		}
		pw := fmt.Sprintf("%v", r[1])
		note := ""
		if len(r) > 3 && r[3] != nil {
			note = fmt.Sprintf("%v", r[3])
		}
		return &KunjiHit{
			TableId:   t.Id,
			TableName: t.Name,
			Key:       kStr,
			Password:  pw,
			Number:    num,
			Note:      note,
		}
	}

	for i := range data.Tables {
		t := &data.Tables[i]
		if t.Name == tableName {
			for _, row := range t.Rows {
				if hit := parseRow(t, row); hit != nil {
					return hit
				}
			}
		}
	}

	if exact {
		return nil
	}

	for i := range data.Tables {
		t := &data.Tables[i]
		if t.Name == tableName {
			continue
		}
		if !strings.Contains(t.Name, tableName) && !strings.Contains(tableName, t.Name) {
			continue
		}
		for _, row := range t.Rows {
			if hit := parseRow(t, row); hit != nil {
				return hit
			}
		}
	}
	return nil
}

func GetKunjiTables() []KunjiTableSummary {
	data := GetKunjiData()
	if data == nil {
		return nil
	}
	res := make([]KunjiTableSummary, len(data.Tables))
	for i, t := range data.Tables {
		res[i] = KunjiTableSummary{
			Id:       t.Id,
			Name:     t.Name,
			Use:      t.Use,
			RowCount: len(t.Rows),
		}
	}
	return res
}

func GetKunjiTable(name string) *KunjiTableView {
	data := GetKunjiData()
	if data == nil {
		return nil
	}
	for _, t := range data.Tables {
		if t.Name == name || strings.Contains(t.Name, name) || strings.Contains(name, t.Name) {
			var rows []KunjiRowView
			for _, r := range t.Rows {
				if len(r) < 3 {
					continue
				}
				num := 0
				switch val := r[2].(type) {
				case float64:
					num = int(val)
				case int:
					num = val
				case string:
					num, _ = strconv.Atoi(val)
				}
				note := ""
				if len(r) > 3 && r[3] != nil {
					note = fmt.Sprintf("%v", r[3])
				}
				rows = append(rows, KunjiRowView{
					Key:      fmt.Sprintf("%v", r[0]),
					Password: fmt.Sprintf("%v", r[1]),
					Number:   num,
					Note:     note,
				})
			}
			return &KunjiTableView{
				Id:   t.Id,
				Name: t.Name,
				Use:  t.Use,
				Rows: rows,
			}
		}
	}
	return nil
}

type ChuKeResult struct {
	NianZhi       string    `json:"nianZhi"`
	YueZhi        string    `json:"yueZhi"`
	RiZhi         string    `json:"riZhi"`
	ShiZhi        string    `json:"shiZhi"`
	Gender        string    `json:"gender"`
	Father        *KunjiHit `json:"father"`
	Mother        *KunjiHit `json:"mother"`
	Spouse        *KunjiHit `json:"spouse"`
	Son           *KunjiHit `json:"son"`
	Daughter      *KunjiHit `json:"daughter"`
	SiblingsByYue *KunjiHit `json:"siblingsByYue"`
	Note          string    `json:"note"`
}

func ChuKeFromSizhu(sizhu SiZhu, gender string) ChuKeResult {
	if gender != "女" {
		gender = "男"
	}
	spouseTable := "木宫甲流度"
	if gender == "女" {
		spouseTable = "金宫甲流度"
	}
	nianZhi := sizhu.Nian.Zhi
	yueZhi := sizhu.Yue.Zhi
	riZhi := sizhu.Ri.Zhi
	shiZhi := sizhu.Shi.Zhi

	var father, mother, spouse, son, daughter, siblingsByYue *KunjiHit
	if nianZhi != "" {
		father = KunjiLookup("乾宫甲流度", nianZhi, true)
		mother = KunjiLookup("坤宫甲流度", nianZhi, true)
	}
	if riZhi != "" {
		spouse = KunjiLookup(spouseTable, riZhi, true)
	}
	if shiZhi != "" {
		son = KunjiLookup("纳艮卦(乙表)", shiZhi, true)
		daughter = KunjiLookup("纳艮卦(丙表)", shiZhi, true)
	}
	if yueZhi != "" {
		siblingsByYue = KunjiLookup("纳比卦(乙表)", yueZhi, true)
	}

	return ChuKeResult{
		NianZhi:       nianZhi,
		YueZhi:        yueZhi,
		RiZhi:         riZhi,
		ShiZhi:        shiZhi,
		Gender:        gender,
		Father:        father,
		Mother:        mother,
		Spouse:        spouse,
		Son:           son,
		Daughter:      daughter,
		SiblingsByYue: siblingsByYue,
		Note:          "大公开12.3：此为初刻。锁刻只认初刻、一步±10/±30/±50或对宫。属相直查另计，不算定时。兄弟人数用纳比甲表，不用月支乙表。",
	}
}

func OppositeZhi(zhi string) string {
	z := NormalizeZodiac(zhi)
	for i, v := range ZodiacList {
		if v == z {
			return ZodiacList[(i+6)%12]
		}
	}
	return ""
}

type OffsetHit struct {
	Method string `json:"method"`
	Delta  int    `json:"delta"`
}

func TryOffsets(baseNo, targetNo int) *OffsetHit {
	if baseNo == 0 || targetNo == 0 {
		return nil
	}
	if baseNo == targetNo {
		return &OffsetHit{Method: "初刻", Delta: 0}
	}
	switch targetNo - baseNo {
	case 10, -10:
		return &OffsetHit{Method: "±10", Delta: targetNo - baseNo}
	case 30, -30:
		return &OffsetHit{Method: "±30", Delta: targetNo - baseNo}
	case 50, -50:
		return &OffsetHit{Method: "±50", Delta: targetNo - baseNo}
	default:
		return nil
	}
}

type LockItem struct {
	Item    string `json:"item"`
	Expect  string `json:"expect"`
	Target  int    `json:"target"`
	ChuKe   int    `json:"chuKe,omitempty"`
	DuiGong int    `json:"duiGong,omitempty"`
	Method  string `json:"method"`
	Matched bool   `json:"matched"`
}

type LockKeResult struct {
	Chu    ChuKeResult `json:"chu"`
	Locks  []LockItem  `json:"locks"`
	Hit    int         `json:"hit"`
	Total  int         `json:"total"`
	KeHits string      `json:"keHits"`
}

type KaokeFacts struct {
	FatherZodiac string `json:"fatherZodiac,omitempty"`
	MotherZodiac string `json:"motherZodiac,omitempty"`
	Siblings     *int   `json:"siblings,omitempty"`
	Brothers     []any  `json:"brothers,omitempty"`
	ChildZodiac  string `json:"childZodiac,omitempty"`
	ChildSex     string `json:"childSex,omitempty"`
	SpouseZodiac string `json:"spouseZodiac,omitempty"`
	FuSang       string `json:"fu_sang,omitempty"`
	MuSang       string `json:"mu_sang,omitempty"`
	BrothersN    *int   `json:"brothers_n,omitempty"`
	WifeAlive    string `json:"wife_alive,omitempty"`
	SonsN        *int   `json:"sons_n,omitempty"`
	DaughtersN   *int   `json:"daughters_n,omitempty"`
	ChildCount   *int   `json:"child_count,omitempty"`
}

func SiblingCount(facts KaokeFacts) *int {
	if facts.Siblings != nil {
		return facts.Siblings
	}
	if facts.BrothersN != nil {
		return facts.BrothersN
	}
	if len(facts.Brothers) > 0 {
		l := len(facts.Brothers)
		return &l
	}
	return nil
}

func LockKeByKunji(sizhu SiZhu, gender string, facts KaokeFacts) LockKeResult {
	if gender != "女" {
		gender = "男"
	}
	chu := ChuKeFromSizhu(sizhu, gender)
	var locks []LockItem
	hit := 0
	total := 0

	if facts.FatherZodiac != "" {
		total++
		expect := KunjiLookup("乾宫甲流度", facts.FatherZodiac, false)
		duiZhi := OppositeZhi(chu.NianZhi)
		var dui *KunjiHit
		if duiZhi != "" {
			dui = KunjiLookup("乾宫甲流度", duiZhi, false)
		}
		var off *OffsetHit
		if expect != nil && chu.Father != nil {
			off = TryOffsets(chu.Father.Number, expect.Number)
		}
		if off == nil && expect != nil && dui != nil {
			if duiOff := TryOffsets(dui.Number, expect.Number); duiOff != nil {
				off = &OffsetHit{Method: "对宫+" + duiOff.Method, Delta: duiOff.Delta}
			}
		}
		if expect != nil && chu.Father != nil && chu.Father.Number == expect.Number {
			off = &OffsetHit{Method: "年支初刻", Delta: 0}
		}
		if expect != nil && dui != nil && dui.Number == expect.Number {
			off = &OffsetHit{Method: "对宫", Delta: 0}
		}
		ok := off != nil
		if ok {
			hit++
		}
		targetNo := 0
		if expect != nil {
			targetNo = expect.Number
		}
		chuKeNo := 0
		if chu.Father != nil {
			chuKeNo = chu.Father.Number
		}
		duiGongNo := 0
		if dui != nil {
			duiGongNo = dui.Number
		}
		method := "未锁"
		if off != nil {
			method = off.Method
		}
		locks = append(locks, LockItem{
			Item:    "父",
			Expect:  facts.FatherZodiac,
			Target:  targetNo,
			ChuKe:   chuKeNo,
			DuiGong: duiGongNo,
			Method:  method,
			Matched: ok,
		})
	}

	if facts.MotherZodiac != "" {
		total++
		expect := KunjiLookup("坤宫甲流度", facts.MotherZodiac, false)
		duiZhi := OppositeZhi(chu.NianZhi)
		var dui *KunjiHit
		if duiZhi != "" {
			dui = KunjiLookup("坤宫甲流度", duiZhi, false)
		}
		var off *OffsetHit
		if expect != nil && chu.Mother != nil {
			off = TryOffsets(chu.Mother.Number, expect.Number)
		}
		if expect != nil && chu.Mother != nil && chu.Mother.Number == expect.Number {
			off = &OffsetHit{Method: "年支初刻", Delta: 0}
		}
		if off == nil && expect != nil && dui != nil && dui.Number == expect.Number {
			off = &OffsetHit{Method: "对宫", Delta: 0}
		}
		ok := off != nil
		if ok {
			hit++
		}
		targetNo := 0
		if expect != nil {
			targetNo = expect.Number
		}
		chuKeNo := 0
		if chu.Mother != nil {
			chuKeNo = chu.Mother.Number
		}
		duiGongNo := 0
		if dui != nil {
			duiGongNo = dui.Number
		}
		method := "未锁"
		if off != nil {
			method = off.Method
		}
		locks = append(locks, LockItem{
			Item:    "母",
			Expect:  facts.MotherZodiac,
			Target:  targetNo,
			ChuKe:   chuKeNo,
			DuiGong: duiGongNo,
			Method:  method,
			Matched: ok,
		})
	}

	nXiong := SiblingCount(facts)
	if nXiong != nil {
		total++
		expect := KunjiLookup("纳比卦(甲表)", strconv.Itoa(*nXiong), false)
		targetNo := 0
		if expect != nil {
			targetNo = expect.Number
			hit++
		}
		locks = append(locks, LockItem{
			Item:    "兄弟人数",
			Expect:  strconv.Itoa(*nXiong),
			Target:  targetNo,
			Method:  "纳比卦甲表直查",
			Matched: expect != nil,
		})
	}

	return LockKeResult{
		Chu:    chu,
		Locks:  locks,
		Hit:    hit,
		Total:  total,
		KeHits: fmt.Sprintf("%d/%d", hit, total),
	}
}

type CheckItem struct {
	Item    string `json:"item"`
	Expect  string `json:"expect"`
	Table   string `json:"table,omitempty"`
	Number  int    `json:"number,omitempty"`
	Text    string `json:"text,omitempty"`
	Note    string `json:"note,omitempty"`
	Matched bool   `json:"matched"`
}

type VerifyQinResult struct {
	Success  bool        `json:"success"`
	Checks   []CheckItem `json:"checks"`
	Verified int         `json:"verified"`
	Total    int         `json:"total"`
}

func ArticleHasZodiac(text string, zhiOrAnimal string) bool {
	if text == "" {
		return false
	}
	z := NormalizeZodiac(zhiOrAnimal)
	animal := ZodiacToAnimal(z)
	if animal == "狗" && (strings.Contains(text, "狗") || strings.Contains(text, "犬")) {
		return true
	}
	return strings.Contains(text, animal) || (z != "" && strings.Contains(text, z))
}

func siblingCountTextOK(text string, n int) bool {
	words := []string{"", "一", "二", "三", "四", "五", "六", "七", "八", "九", "十"}
	if n < 1 || n >= len(words) {
		return false
	}
	if n == 10 {
		return strings.Contains(text, "兄弟") && strings.Contains(text, "十")
	}
	if n == 1 {
		return strings.Contains(text, "只身") || strings.Contains(text, "一人")
	}
	return strings.Contains(text, "兄弟") && strings.Contains(text, words[n])
}

func VerifyQinFacts(sizhu SiZhu, gender string, facts KaokeFacts) VerifyQinResult {
	if gender != "女" {
		gender = "男"
	}
	res := VerifyQinResult{
		Success: true,
	}

	if facts.FatherZodiac != "" {
		res.Total++
		z := NormalizeZodiac(facts.FatherZodiac)
		if z == "" {
			z = facts.FatherZodiac
		}
		hit := KunjiLookup("乾宫甲流度", z, true)
		if hit != nil {
			art, _ := storage.GetArticleFromCache(hit.Number)
			text := ""
			if art != nil {
				text = art.OriginalText
			}
			ok := ArticleHasZodiac(text, facts.FatherZodiac) && strings.Contains(text, "父")
			res.Checks = append(res.Checks, CheckItem{
				Item:    "父生肖",
				Expect:  facts.FatherZodiac,
				Table:   hit.TableName,
				Number:  hit.Number,
				Text:    text,
				Matched: ok,
			})
			if ok {
				res.Verified++
			}
		}
	}

	if facts.MotherZodiac != "" {
		res.Total++
		z := NormalizeZodiac(facts.MotherZodiac)
		if z == "" {
			z = facts.MotherZodiac
		}
		hit := KunjiLookup("坤宫甲流度", z, true)
		if hit != nil {
			art, _ := storage.GetArticleFromCache(hit.Number)
			text := ""
			if art != nil {
				text = art.OriginalText
			}
			ok := ArticleHasZodiac(text, facts.MotherZodiac) && strings.Contains(text, "母")
			res.Checks = append(res.Checks, CheckItem{
				Item:    "母生肖",
				Expect:  facts.MotherZodiac,
				Table:   hit.TableName,
				Number:  hit.Number,
				Text:    text,
				Matched: ok,
			})
			if ok {
				res.Verified++
			}
		}
	}

	nXiong := SiblingCount(facts)
	if nXiong != nil {
		res.Total++
		hit := KunjiLookup("纳比卦(甲表)", strconv.Itoa(*nXiong), false)
		if hit != nil {
			art, _ := storage.GetArticleFromCache(hit.Number)
			text := ""
			if art != nil {
				text = art.OriginalText
			}
			res.Checks = append(res.Checks, CheckItem{
				Item:    "兄弟人数",
				Expect:  strconv.Itoa(*nXiong),
				Table:   hit.TableName,
				Number:  hit.Number,
				Text:    text,
				Note:    hit.Note,
				Matched: siblingCountTextOK(text, *nXiong),
			})
			if siblingCountTextOK(text, *nXiong) {
				res.Verified++
			}
		}
	}

	if facts.ChildZodiac != "" {
		res.Total++
		childTable := "纳艮卦(乙表)"
		if facts.ChildSex == "女" {
			childTable = "纳艮卦(丙表)"
		}
		z := NormalizeZodiac(facts.ChildZodiac)
		if z == "" {
			z = facts.ChildZodiac
		}
		hit := KunjiLookup(childTable, z, true)
		if hit != nil {
			art, _ := storage.GetArticleFromCache(hit.Number)
			text := ""
			if art != nil {
				text = art.OriginalText
			}
			role := "子"
			if facts.ChildSex == "女" {
				role = "女"
			}
			ok := ArticleHasZodiac(text, facts.ChildZodiac) && strings.Contains(text, role)
			res.Checks = append(res.Checks, CheckItem{
				Item:    "子女生肖",
				Expect:  facts.ChildZodiac,
				Table:   hit.TableName,
				Number:  hit.Number,
				Text:    text,
				Matched: ok,
			})
			if ok {
				res.Verified++
			}
		}
	}

	if facts.SpouseZodiac != "" {
		res.Total++
		z := NormalizeZodiac(facts.SpouseZodiac)
		if z == "" {
			z = facts.SpouseZodiac
		}
		table := "木宫甲流度"
		role := "妻"
		if gender == "女" {
			table = "金宫甲流度"
			role = "夫"
		}
		hit := KunjiLookup(table, z, true)
		if hit != nil {
			art, _ := storage.GetArticleFromCache(hit.Number)
			text := ""
			if art != nil {
				text = art.OriginalText
			}
			ok := ArticleHasZodiac(text, facts.SpouseZodiac) && strings.Contains(text, role)
			res.Checks = append(res.Checks, CheckItem{
				Item:    "妻生肖",
				Expect:  facts.SpouseZodiac,
				Table:   hit.TableName,
				Number:  hit.Number,
				Text:    text,
				Matched: ok,
			})
			if ok {
				res.Verified++
			}
		}
	}

	if facts.FatherZodiac != "" && facts.MotherZodiac != "" {
		res.Total++
		fz := NormalizeZodiac(facts.FatherZodiac)
		if fz == "" {
			fz = facts.FatherZodiac
		}
		mz := NormalizeZodiac(facts.MotherZodiac)
		if mz == "" {
			mz = facts.MotherZodiac
		}
		fa := strings.ReplaceAll(ZodiacToAnimal(fz), "狗", "犬")
		ma := strings.ReplaceAll(ZodiacToAnimal(mz), "狗", "犬")
		var pair *KunjiHit
		tableName := ""
		if fz == mz {
			pair = KunjiLookup("乾坤甲流度", fz, true)
			tableName = "乾坤甲流度"
		} else {
			pair = KunjiLookup("乾坤甲流度(异肖)", fmt.Sprintf("父%s母%s", fa, ma), true)
			tableName = "乾坤甲流度(异肖)"
		}
		if pair != nil {
			art, _ := storage.GetArticleFromCache(pair.Number)
			text := ""
			if art != nil {
				text = art.OriginalText
			}
			res.Checks = append(res.Checks, CheckItem{
				Item:    "父母合参",
				Expect:  fmt.Sprintf("父%s母%s", fa, ma),
				Table:   tableName,
				Number:  pair.Number,
				Text:    text,
				Matched: true,
			})
			res.Verified++
		} else {
			res.Checks = append(res.Checks, CheckItem{
				Item:    "父母合参",
				Expect:  fmt.Sprintf("父%s母%s", fa, ma),
				Matched: false,
			})
		}
	}

	return res
}
