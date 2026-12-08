package api

import (
	"github.com/gin-gonic/gin"
)

// registerReferenceRoutes 只读的规则、条文、坤集表、事件考证等查询接口（无需登录）。
func registerReferenceRoutes(api *gin.RouterGroup) {
	// 坤集表数据与匹配
	kj := api.Group("/kunji")
	{
		kj.GET("/tables", HandleKunjiTables)
		kj.GET("/table/:name", HandleKunjiTableByName)
		kj.GET("/lookup", HandleKunjiLookup)
	}

	// 事件×岁考证（库内已验证的事件块）
	ev := api.Group("/event-age")
	{
		ev.GET("/blocks", HandleEventBlocks)
		ev.GET("/lookup", HandleEventAgeLookup)
	}

	// 十九法第十八法：加减秘数考刻（基数推导 + 倍数候选枚举）
	s18 := api.Group("/secret18")
	{
		s18.GET("/base", HandleSecret18Base)
		s18.GET("/candidates", HandleSecret18Candidates)
	}

	// 条文与规则查询
	api.GET("/tiaowen/:no", HandleGetTiaowen)
	api.GET("/tiarticles/:no", HandleGetTiaowen)
	api.GET("/tiarticles", HandleGetTiaowenList)
	api.GET("/rules/:key", HandleGetRuleByKey)

}
