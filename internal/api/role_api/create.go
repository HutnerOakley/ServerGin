package role_api

import (
	"ServeGin/internal/utils/res"
	"ServeGin/internal/utils/validate"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

/*
角色创建请求
*/
type CreateRequest struct {
	Name  string `json:"name" binding:"required" label:"角色标识名"`
	Title string `json:"title" label:"名称"`
	Desc  string `json:"desc" label:"描述"`
	Sort  int    `json:"sort" label:"排序"`
}

/*
创建角色视图
*/
func (r *RoleApi) CreateRoleView(c *gin.Context) {

	var req CreateRequest
	// 参数绑定
	if err := c.ShouldBindJSON(&req); err != nil {
		msg := validate.ValidateError(err)
		res.FailWithMsg(msg, c)
		return
	}

	// 调用service
	err := r.roleService.CreateRole(c.Request.Context(), req.Name, req.Title, req.Desc, req.Sort)
	if err != nil {
		logrus.Errorf("创建角色失败: %v", err)
		res.FailWithMsg("创建角色失败", c)
		return
	}
	res.OKWithMsg("创建成功", c)
}
