package api_res_api

import (
	"ServeGin/internal/utils/res"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

/*
列表返回响应
*/
type ListResponse struct {
	ID     uint   `json:"id"`
	Name   string `json:"name"`
	Path   string `json:"path"`
	Method string `json:"method"`
}

/*
获取api资源列表
*/
func (r *ResourceApi) ListView(c *gin.Context) {

	ApiList, err := r.apiService.ListApi(c.Request.Context())
	if err != nil {
		logrus.Errorf("获取api资源列表失败: %v", err)
		res.FailWithMsg("获取api资源列表失败", c)
		return
	}
	// 把数据库查询出来的ApiList转成ListResponse
	dataList := make([]ListResponse, 0, len(ApiList))
	for _, item := range ApiList {
		dataList = append(dataList, ListResponse{
			ID:     item.ID,
			Name:   item.Name,
			Path:   item.Path,
			Method: item.Method,
		})
	}
	res.OkWithData(dataList, c)
}
