package api

import (
	"net/http"
	"strconv"

	"tbgo/internal/engine"
	"tbgo/internal/pillars"

	"github.com/gin-gonic/gin"
)

// HandleCalendarPlaces 出生地表（经度与时区），前端据此生成出生地下拉框；业务数据只在后端维护。
func HandleCalendarPlaces(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{
		"places":    pillars.Places,
		"timezones": pillars.AllowedTimezones(),
	}})
}

// HandleCalendarInfo 输入出生日期时的历法提示：该年有无闰月、所选日期的农历。
func HandleCalendarInfo(c *gin.Context) {
	y, e1 := strconv.Atoi(c.Query("year"))
	m, e2 := strconv.Atoi(c.Query("month"))
	d, e3 := strconv.Atoi(c.Query("day"))
	if e1 != nil || e2 != nil || e3 != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "year、month、day 必须是整数"})
		return
	}
	if err := pillars.ValidateClock(y, m, d, 12, 0); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": engine.GetCalendarHint(y, m, d)})
}
