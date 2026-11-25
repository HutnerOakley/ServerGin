package api_res_api

import (
	"ServeGin/internal/utils/res"
	"ServeGin/internal/utils/validate"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

/*
修改api资源请求
*/
type UpdateApiRequest struct {
	Name   *string `json:"name" label:"api名称"`
	Group  *string `json:"group" label:"分组"`
	Status *int8   `json:"status" label:"状态"`
}

/*
修改api资源
*/
func (r *ResourceApi) UpdateApiView(c *gin.Context) {
	// 获取路径参数
	id, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	if err != nil {
		res.FailWithMsg("无效的资源ID", c)
		return
	}

	// 参数解析
	var req UpdateApiRequest
	if err := c.ShouldBind(&req); err != nil {
		msg := validate.ValidateError(err)
		res.FailWithMsg(msg, c)
		return
	}

	// 调用service
	err = r.apiService.UpdateApi(c.Request.Context(), uint(id), req.Name, req.Group, req.Status)
	if err != nil {
		logrus.Errorf("修改api资源失败: %v", err)
		res.FailWithMsg("修改api资源失败", c)
		return
	}
	res.OKWithMsg("修改api资源成功", c)
}
