package api

import (
	"github.com/gin-gonic/gin"
)

// registerCalcRoutes 排盘类接口：测算、考刻、皇极，以及出生地表与闰月提示。都走测算限流。
func registerCalcRoutes(api *gin.RouterGroup, calculationLimiter *ipRateLimiter) {
	// 测算核心接口
	calc := api.Group("/calculation")
	calc.Use(calculationLimiter.Middleware())
	{
		calc.POST("/result", HandleCalculationResult)
		calc.POST("/full", HandleCalculationFull)
		calc.GET("/huangji", HandleHuangJi)
		calc.POST("/calibrate", HandleCalibrate)
	}
	api.POST("/calculate", calculationLimiter.Middleware(), HandleCalculationResult)

	// 历法辅助：出生地表（真太阳时用）与输入日期时的闰月/农历提示
	cal := api.Group("/calendar")
	cal.Use(calculationLimiter.Middleware())
	{
		cal.GET("/places", HandleCalendarPlaces)
		cal.GET("/info", HandleCalendarInfo)
	}

}
