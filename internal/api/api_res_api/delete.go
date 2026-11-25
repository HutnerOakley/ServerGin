package api_res_api

import (
	"ServeGin/internal/utils/res"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

/*
删除api资源
*/
func (r *ResourceApi) DeleteAPIView(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	if err != nil {
		res.FailWithMsg("无效的资源ID", c)
		return
	}

	err = r.apiService.DeleteApi(c.Request.Context(), uint(id))
	if err != nil {
		logrus.Errorf("删除api资源失败: %v", err)
		res.FailWithMsg("删除api资源失败", c)
		return
	}
	res.OKWithMsg("删除成功", c)
}
