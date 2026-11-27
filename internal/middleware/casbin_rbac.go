package middleware

import (
	"ServeGin/internal/service/rbac_ser"
	"ServeGin/internal/utils/res"
	"strconv"

	"github.com/casbin/casbin/v3"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

/*
Casbin中间件，处理
*/
func CasbinMiddleware(enforcer *casbin.SyncedEnforcer, perService *rbac_ser.PermissionService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1.获取userid
		userIdAny, exists := c.Get("userID")
		if !exists {
			res.FailWithMsg("未登录", c)
			c.Abort()
			return
		}

		userId, ok := userIdAny.(uint)
		if !ok {
			res.FailWithMsg("用户身份信息异常", c)
			c.Abort()
			return
		}

		// 2.查询用户当前有效的roleIDs
		roleIds, err := perService.GetRoleIDs(c.Request.Context(), userId)
		if err != nil {
			logrus.Errorf("查询用户角色失败: %v", err)
			res.FailWithMsg("权限查询异常", c)
			c.Abort()
			return
		}

		// 3.获取 c.FullPath() 和 HTTP Method
		path := c.FullPath()
		method := c.Request.Method

		// 4.遍历 RoleIDs 调用enforcer.Enforce()
		for _, roleId := range roleIds {
			// 转换成字符串
			sub := strconv.FormatUint(uint64(roleId), 10)
			allow, err := enforcer.Enforce(sub, path, method)
			if err != nil {
				logrus.Errorf("Casbin鉴权异常, roleId:%s obj:%s act:%s err:%v", roleId, path, method, err)
				res.FailWithMsg("权限校验失败", c)
				c.Abort()
				return
			}
			if allow {
				// 只要有一个角色有权限，就放行
				c.Next()
				return
			}
		}

		// 5.所有角色均无权限
		res.FailWithMsg("权限不足，拒绝访问", c)
		c.Abort()
	}
}
