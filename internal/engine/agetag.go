package engine

import (
	"regexp"
	"strconv"

	"tbgo/internal/storage"
)

// 条文年龄标签核对。
//
// 库里约 57% 的条文带 age_info（"47岁" 或 "21岁、22岁"），属于流年条文。
// 任何“人 + 岁数 → 条文号”的取数链，只要产出的条文带标签，标签就应包含该岁数。
// 这是可以独立复核的客观检查：不依赖命例事实，也不依赖任何一家的取数公式。
// 实测（随机 40–150 个生辰）：十四表约 72% 吻合、16% 差一岁；
// 张椿来 1–80 岁流年取数仅约 1.6% 吻合，与随机相当。
const (
	AgeMatch    = "吻合"
	AgeNear     = "差一岁"
	AgeMismatch = "不吻合"
	AgeNoTag    = "无标签"
)

var ageTagRe = regexp.MustCompile(`(\d+)岁`)

// ArticleAges 返回条文标签中的岁数；无标签或条文不存在返回 nil。
func ArticleAges(no int) []int {
	art, ok := storage.GetArticleFromCache(no)
	if !ok || art == nil || art.AgeInfo == "" {
		return nil
	}
	var out []int
	for _, m := range ageTagRe.FindAllStringSubmatch(art.AgeInfo, -1) {
		if v, err := strconv.Atoi(m[1]); err == nil {
			out = append(out, v)
		}
	}
	return out
}

// AgeTagCheck 核对条文标签是否包含所查岁数。
func AgeTagCheck(no, age int) string {
	ages := ArticleAges(no)
	if len(ages) == 0 {
		return AgeNoTag
	}
	near := false
	for _, a := range ages {
		if a == age {
			return AgeMatch
		}
		if a == age-1 || a == age+1 {
			near = true
		}
	}
	if near {
		return AgeNear
	}
	return AgeMismatch
}
