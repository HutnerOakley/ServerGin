package role_api

import (
	"ServeGin/internal/utils/res"
	"ServeGin/internal/utils/validate"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

/*
角色详细响应
*/
type DetailResponse struct {
	ID          uint      `json:"id"`
	Name        string    `json:"name"`
	Title       string    `json:"title"`
	Desc        string    `json:"desc"`
	Status      int8      `json:"status"`
	Sort        int       `json:"sort"`
	CreatedTime time.Time `json:"created_time"`
	UpdatedTime time.Time `json:"updated_time"`
}

/*
获取角色详情视图
*/
func (r *RoleApi) DetailRoleView(c *gin.Context) {

	id, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	if err != nil {
		res.FailWithMsg("无效的ID", c)
	}

	// 参数绑定
	var deq DetailResponse
	if err := c.ShouldBind(&deq); err != nil {
		msg := validate.ValidateError(err)
		res.FailWithMsg(msg, c)
		return
	}

	// 调用service
	roleModel, err := r.roleService.GetRole(c.Request.Context(), uint(id))
	if err != nil {
		logrus.Errorf("获取角色信息失败: %v", err)
		res.FailWithMsg("获取角色详细信息失败", c)
		return
	}
	data := DetailResponse{
		ID:          roleModel.ID,
		Name:        roleModel.Name,
		Title:       roleModel.Title,
		Desc:        roleModel.Desc,
		Sort:        roleModel.Sort,
		Status:      roleModel.Status,
		CreatedTime: roleModel.CreatedTime,
		UpdatedTime: roleModel.UpdatedTime,
	}
	res.OkWithData(data, c)
}
