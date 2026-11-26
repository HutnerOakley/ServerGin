package role_api

import "ServeGin/internal/service/role_ser"

type RoleApi struct {
	roleService *role_ser.RoleService
}
