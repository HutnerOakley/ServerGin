package role_api

import (
	"ServeGin/internal/utils/res"
	"ServeGin/internal/utils/validate"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

/*
查询参数
*/
type ListRoleRequest struct {
	// form标签用于绑定URL Query参数
	// binding 标签用于校验：如果传了，只能是 0 或 1（omitempty 表示如果不传则不校验）
	Status *int8 `form:"status" binding:"omitempty,oneof=0 1" label:"状态"`
}

/*
列表响应
*/
type ListRoleResponse struct {
	ID     uint   `json:"id"`
	Name   string `json:"name"`
	Title  string `json:"title"`
	Status int8   `json:"status"`
}

/*
角色列表视图
*/
func (r *RoleApi) ListRoleView(c *gin.Context) {

	// 绑定Query参数
	var req ListRoleRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		msg := validate.ValidateError(err)
		res.FailWithMsg(msg, c)
		return
	}

	// 调用service
	roleList, err := r.roleService.ListRole(c.Request.Context(), req.Status)
	if err != nil {
		logrus.Errorf("获取角色列表失败: %v", err)
		res.FailWithMsg("获取角色列表失败", c)
		return
	}

	// 查询出来的ApiList转成ListResponse
	dataList := make([]ListRoleResponse, 0, len(roleList))
	for _, item := range roleList {
		dataList = append(dataList, ListRoleResponse{
			ID:     item.ID,
			Name:   item.Name,
			Title:  item.Title,
			Status: item.Status,
		})
	}
	res.OkWithData(dataList, c)
}
