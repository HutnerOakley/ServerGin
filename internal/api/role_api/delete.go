package role_api

import (
	"ServeGin/internal/utils/res"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

/*
删除角色视图
*/
func (r *RoleApi) DeleteRoleView(c *gin.Context) {

	id, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	if err != nil {
		res.FailWithMsg("无效的ID", c)
	}

	err = r.roleService.DeleteRole(c.Request.Context(), uint(id))
	if err != nil {
		logrus.Errorf("删除角色资源失败: %v", err)
		res.FailWithMsg("删除角色资源成功", c)
		return
	}
	res.OKWithMsg("删除成功", c)
}
