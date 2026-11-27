package routers

import (
	"ServeGin/internal/api"
	"ServeGin/internal/global"
	"ServeGin/internal/middleware"
	"ServeGin/internal/service/rbac_ser"

	"github.com/gin-gonic/gin"
)

/*
Api资源路由
*/
func ApiRouter(g *gin.RouterGroup) {
	resApi := api.App.ResourceApi
	perService := rbac_ser.NewPermissionService()

	// 子路由
	resGroup := g.Group("/resources").Use(
		middleware.JWTAuthMiddleware(),
		middleware.CasbinMiddleware(global.Casbin, perService),
	)

	// 挂载到resGroup上
	{
		resGroup.POST("", resApi.CreateApiView)
		resGroup.PATCH("/:id", resApi.UpdateApiView)
		resGroup.GET(":id", resApi.DetailApiView)
		resGroup.GET("", resApi.ListView)
		resGroup.DELETE("/:id", resApi.DeleteAPIView)
	}

}
