package api_res_api

import (
	"ServeGin/internal/utils/res"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

/*
详情响应
*/
type DetailResponse struct {
	ID          uint      `json:"id"`
	Name        string    `json:"name"`
	Path        string    `json:"path"`
	Method      string    `json:"method"`
	Group       string    `json:"group"`
	Status      int8      `json:"status"`
	CreatedTime time.Time `json:"created_time"`
	UpdatedTime time.Time `json:"updated_time"`
}

/*
获取api资源详细信息
*/
func (r *ResourceApi) DetailApiView(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	if err != nil {
		res.FailWithMsg("无效的id", c)
		return
	}

	api, err := r.apiService.GetApiById(c.Request.Context(), uint(id))
	if err != nil {
		logrus.Errorf("获取api资源失败: %v", err)
		res.FailWithMsg("获取api资源详细信息", c)
		return
	}

	data := DetailResponse{
		ID:          api.ID,
		Name:        api.Name,
		Path:        api.Path,
		Method:      api.Method,
		Group:       api.Group,
		Status:      api.Status,
		CreatedTime: api.CreatedTime,
		UpdatedTime: api.UpdatedTime,
	}
	res.OkWithData(data, c)
}
