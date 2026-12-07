package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"tbgo/internal/engine"
)

// pillarFromQuery 把“丙申”这样的两字柱拆成 Pillar；长度不对返回 false（§11.6 在边界一次拒绝）。
func pillarFromQuery(s string) (engine.Pillar, bool) {
	r := []rune(s)
	if len(r) != 2 {
		return engine.Pillar{}, false
	}
	return engine.Pillar{Gan: string(r[0]), Zhi: string(r[1])}, true
}

// HandleSecret18Base 第十八法基数：year、month 为两字干支，gender 必须是 male（女命书中未给）。
func HandleSecret18Base(c *gin.Context) {
	y, ok1 := pillarFromQuery(c.Query("year"))
	m, ok2 := pillarFromQuery(c.Query("month"))
	g := c.Query("gender")
	if !ok1 || !ok2 || (g != "male" && g != "female") {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "year、month 须为两字干支，gender 须为 male 或 female"})
		return
	}
	res, err := engine.Secret18Base(y, m, g == "male")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": res, "verdict": secret18Verdict})
}

const secret18Verdict = "未验证：书例 18 个号 17 个与库相符，倍数由事实挑选，命运无法独立核对"

// HandleSecret18Candidates 从 from 出发，用第 set 套第 idx 个秘数，枚举倍数 1..maxK 的候选条文。
func HandleSecret18Candidates(c *gin.Context) {
	from, e1 := strconv.Atoi(c.Query("from"))
	set, e2 := strconv.Atoi(c.Query("set"))
	idx, e3 := strconv.Atoi(c.Query("idx"))
	maxK := 40
	if v := c.Query("maxK"); v != "" {
		n, e := strconv.Atoi(v)
		if e != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "maxK 须为整数"})
			return
		}
		maxK = n
	}
	if e1 != nil || e2 != nil || e3 != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "from、set、idx 须为整数"})
		return
	}
	strides, err := engine.Secret18Set(set)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	if idx < 0 || idx >= len(strides) {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "idx 超出该套秘数范围"})
		return
	}
	cands, err := engine.Secret18Candidates(from, strides[idx], maxK)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true, "verdict": secret18Verdict,
		"data": gin.H{"from": from, "set": set, "idx": idx, "stride": strides[idx], "strides": strides, "candidates": cands},
	})
}
