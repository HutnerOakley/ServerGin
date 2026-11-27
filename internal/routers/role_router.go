package routers

import (
	"ServeGin/internal/api"
	"ServeGin/internal/global"
	"ServeGin/internal/middleware"
	"ServeGin/internal/service/rbac_ser"

	"github.com/gin-gonic/gin"
)

func RoleRouter(g *gin.RouterGroup) {
	roleApi := api.App.RoleApi
	perService := rbac_ser.NewPermissionService()

	// 子路由
	roleGroup := g.Group("/roles").Use(
		middleware.JWTAuthMiddleware(),
		middleware.CasbinMiddleware(global.Casbin, perService),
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
