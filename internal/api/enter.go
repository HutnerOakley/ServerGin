package api

import (
	"ServeGin/internal/api/api_res_api"
	"ServeGin/internal/api/user_api"
)

/*
api结构体
*/
type Api struct {
	UserApi     user_api.UserApi        // 用户api
	ResourceApi api_res_api.ResourceApi // api资源
}

var App = new(Api)
