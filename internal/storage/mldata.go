package storage

import (
	"encoding/json"
	"fmt"
	"log"
	"sync"
)

// Rule 铁板与紫微推演规则结构体（紧凑对齐，降低内存开销）
type Rule struct {
	ID          int             `json:"id"`
	Category    string          `json:"category"`
	Subcategory string          `json:"subcategory"`
	RuleKey     string          `json:"rule_key"`
	RuleData    json.RawMessage `json:"rule_data"`
	RuleDataRaw string          `json:"rule_data_raw,omitempty"`
	Description string          `json:"description"`
	Priority    int             `json:"priority"`
	CreatedAt   string          `json:"created_at"`
}

// Article 铁板神数条文紧凑结构体
type Article struct {
	ID           int      `json:"id"`
	Category     string   `json:"category"`
	TiaowenNo    int      `json:"tiaowen_no"`
	OriginalText string   `json:"original_text"`
	Content      string   `json:"content"`
	AgeInfo      string   `json:"age_info"`
	Baihua       string   `json:"baihua"`
	Explanation  string   `json:"explanation"`
	Aspects      []string `json:"aspects"`
	AspectsRaw   string   `json:"aspects_raw,omitempty"`
	FortuneLevel string   `json:"fortune_level"`
	FortuneDesc  string   `json:"fortune_desc"`
	Tags         []string `json:"tags"`
}

// 超高速只读内存缓存：条文最大编号约13000，使用定长指针数组 + map 双轨寻址
// 数组寻址为 O(1) 汇编级下标访问（~1ns，零锁竞争，零内存分配）
const maxArticleNo = 14000

var (
	ruleMap      = make(map[string]Rule, 64)
	articleArray [maxArticleNo]*Article
	articleMap   = make(map[int]*Article, 12500)
	cacheOnce    sync.Once
	totalRules   int
	totalArts    int
)

// InitCache 预热加载规则与条文至高性能紧凑内存缓存
func InitCache() error {
	log.Println("[CACHE] 正在从 mldata.db 加载规则与条文到超高速缓存...")

	// 1. 加载 tb_rule
	ruleRows, err := TbDB.Query("SELECT id, category, COALESCE(subcategory, ''), rule_key, rule_data, COALESCE(description, ''), priority, created_at FROM tb_rule")
	if err != nil {
		return fmt.Errorf("读取 tb_rule 失败: %w", err)
	}
	defer ruleRows.Close()

	rCount := 0
	ruleRowNumber := 0
	for ruleRows.Next() {
		ruleRowNumber++
		var r Rule
		var rawData string
		if err := ruleRows.Scan(&r.ID, &r.Category, &r.Subcategory, &r.RuleKey, &rawData, &r.Description, &r.Priority, &r.CreatedAt); err != nil {
			return fmt.Errorf("扫描 tb_rule 第 %d 行失败: %w", ruleRowNumber, err)
		}
		r.RuleDataRaw = rawData
		r.RuleData = json.RawMessage(rawData)
		ruleMap[r.RuleKey] = r
		rCount++
	}
	if err := ruleRows.Err(); err != nil {
		return fmt.Errorf("遍历 tb_rule 失败: %w", err)
	}
	if err := ruleRows.Close(); err != nil {
		return fmt.Errorf("关闭 tb_rule 查询失败: %w", err)
	}

	// 2. 加载 tb_data (条文)
	artRows, err := TbDB.Query(`
		SELECT id, category, tiaowen_no, original_text, COALESCE(age_info, ''), COALESCE(baihua, ''),
		       COALESCE(explanation, ''), COALESCE(aspects, ''), COALESCE(fortune_level, ''), COALESCE(fortune_desc, ''),
		       COALESCE(content_plain, ''), COALESCE(tags, '')
		FROM tb_data
	`)
	if err != nil {
		return fmt.Errorf("读取 tb_data 失败: %w", err)
	}
	defer artRows.Close()

	aCount := 0
	articleRowNumber := 0
	for artRows.Next() {
		articleRowNumber++
		a := new(Article)
		var rawAspects, plainContent, rawTags string
		if err := artRows.Scan(&a.ID, &a.Category, &a.TiaowenNo, &a.OriginalText, &a.AgeInfo, &a.Baihua, &a.Explanation, &rawAspects, &a.FortuneLevel, &a.FortuneDesc, &plainContent, &rawTags); err != nil {
			return fmt.Errorf("扫描 tb_data 第 %d 行失败: %w", articleRowNumber, err)
		}
		a.AspectsRaw = rawAspects
		if rawAspects != "" {
			_ = json.Unmarshal([]byte(rawAspects), &a.Aspects)
		}
		if rawTags != "" {
			_ = json.Unmarshal([]byte(rawTags), &a.Tags)
		}
		if plainContent != "" {
			a.Content = plainContent
		} else {
			a.Content = a.OriginalText
		}

		if a.TiaowenNo > 0 && a.TiaowenNo < maxArticleNo {
			articleArray[a.TiaowenNo] = a
		}
		articleMap[a.TiaowenNo] = a
		aCount++
	}
	if err := artRows.Err(); err != nil {
		return fmt.Errorf("遍历 tb_data 失败: %w", err)
	}
	if err := artRows.Close(); err != nil {
		return fmt.Errorf("关闭 tb_data 查询失败: %w", err)
	}

	totalRules = rCount
	totalArts = aCount
	log.Printf("[CACHE] 成功载入 %d 条规则，%d 条条文（定长只读数组寻址已就绪）", rCount, aCount)
	return nil
}

// GetRuleFromCache 高速获取规则（无锁并发安全）
func GetRuleFromCache(key string) (Rule, bool) {
	r, ok := ruleMap[key]
	return r, ok
}

// GetArticleFromCache 极致性能获取条文（下标 O(1) 寻址，0ns 锁等待）
func GetArticleFromCache(no int) (*Article, bool) {
	if no > 0 && no < maxArticleNo {
		a := articleArray[no]
		if a != nil {
			return a, true
		}
	}
	a, ok := articleMap[no]
	return a, ok
}

// GetRuleCount 获取规则缓存总数
func GetRuleCount() int {
	return totalRules
}

// GetArticleCount 获取条文缓存总数
func GetArticleCount() int {
	return totalArts
}

// SelfCheckP4 附录P八卦加则核心门禁自检（预期 5838）
func SelfCheckP4() bool {
	art, ok := GetArticleFromCache(5838)
	return ok && art != nil
}

// FilterArticles 按分类筛选条文
func FilterArticles(category string) []Article {
	var list []Article
	for _, art := range articleMap {
		if art != nil && (category == "" || art.Category == category) {
			list = append(list, *art)
		}
	}
	return list
}
