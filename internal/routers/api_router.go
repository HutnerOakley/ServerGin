package routers

import (
	"ServeGin/internal/api"
	"ServeGin/internal/global"
	"ServeGin/internal/middleware"
	"ServeGin/internal/service/user_ser"

	"github.com/gin-gonic/gin"
)

/*
Api资源路由
*/
func ApiRouter(g *gin.RouterGroup) {
	resApi := api.App.ResourceApi
	userService := user_ser.NewUserService()

	// 子路由
	resGroup := g.Group("/resources").Use(
		middleware.JWTAuthMiddleware(),
		middleware.CasbinMiddleware(global.Casbin, userService),
	)

	// 挂载到resGroup上
	{
		resGroup.POST("/create", resApi.CreateApiView)
		resGroup.PATCH("/update/:id", resApi.UpdateApiView)
		resGroup.GET("/datail/:id", resApi.DetailApiView)
		resGroup.GET("/list", resApi.ListView)
		resGroup.DELETE("delete/:id", resApi.DeleteAPIView)
	}

}
