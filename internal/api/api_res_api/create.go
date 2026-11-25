package api_res_api

import (
	"ServeGin/internal/utils/res"
	"ServeGin/internal/utils/validate"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

/*
创建api资源请求
*/
type CreateApiRequest struct {
	Name   string `json:"name" binding:"required" label:"api名称"`
	Path   string `json:"path" binding:"required" label:"api路径"`
	Method string `json:"method" binding:"required,oneof=GET POST PUT PATCH DELETE" label:"请求方式"`
	Group  string `json:"group" label:"分组"`
}

/*
创建api资源视图
*/
func (r *ResourceApi) CreateApiView(c *gin.Context) {
	var apiRequest CreateApiRequest
	if err := c.ShouldBind(&apiRequest); err != nil {
		msg := validate.ValidateError(err)
		res.FailWithMsg(msg, c)
		return
	}

	err := r.apiService.CreateApi(c.Request.Context(), apiRequest.Name, apiRequest.Path, apiRequest.Method, apiRequest.Group)
	if err != nil {
		logrus.Errorf("创建api资源失败: %v", err)
		res.FailWithMsg("创建api资源失败", c)
		return
	}

	res.OKWithMsg("创建api资源成功", c)
}
