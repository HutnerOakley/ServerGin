package routers

import (
	"ServeGin/internal/api"
	"ServeGin/internal/global"
	"ServeGin/internal/middleware"
	"ServeGin/internal/service/user_ser"

	"github.com/gin-gonic/gin"
)

func RoleRouter(g *gin.RouterGroup) {
	roleApi := api.App.RoleApi
	userService := user_ser.NewUserService()

	// 子路由
	roleGroup := g.Group("/roles").Use(
		middleware.JWTAuthMiddleware(),
		middleware.CasbinMiddleware(global.Casbin, userService),
	)

	// 挂载到roleGroup上
	{
		roleGroup.POST("", roleApi.CreateRoleView)
		roleGroup.PATCH("/:id", roleApi.UpdateRoleView)
		roleGroup.GET("/:id", roleApi.DetailRoleView)
		roleGroup.GET("", roleApi.ListRoleView)
		roleGroup.DELETE("/:id", roleApi.DeleteRoleView)
	}

}
