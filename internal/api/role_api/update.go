package role_api

import (
	"ServeGin/internal/utils/res"
	"ServeGin/internal/utils/validate"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

/*
更新角色请求
*/
type UpdateRequest struct {
	Title  *string `json:"title" label:"名称"`
	Desc   *string `json:"desc" label:"描述"`
	Sort   *int    `json:"sort" label:"排序"`
	Status *int8   `json:"status" label:"状态"`
}

/*
更新角色视图
*/
func (r *RoleApi) UpdateRoleView(c *gin.Context) {

	// 获取路径参数
	id, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	if err != nil {
		res.FailWithMsg("无效的角色ID", c)
		return
	}

	// 参数解析
	var ueq UpdateRequest
	if err := c.ShouldBind(&ueq); err != nil {
		msg := validate.ValidateError(err)
		res.FailWithMsg(msg, c)
		return
	}

	// 调用service
	err = r.roleService.UpdateRole(c.Request.Context(), uint(id), ueq.Title, ueq.Desc, ueq.Sort, ueq.Status)
	if err != nil {
		logrus.Errorf("更新角色失败: %v", err)
		res.FailWithMsg("更新角色失败", c)
		return
	}

	res.OKWithMsg("更新角色成功", c)
}
