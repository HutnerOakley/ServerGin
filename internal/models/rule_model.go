package models

type Meta struct {
	Icon  string `gorm:"size:256;comment:图标" json:"icon"`
	Title string `gorm:"size:16;comment:标题" json:"title"`
}

/*
菜单表
*/
type MenusModel struct {
	BaseModel
	ParentID   uint                          `gorm:"default:0;index;comment:父菜单ID，0为顶级" json:"parentId"`
	Children   []*MenusModel                 `gorm:"-" json:"children"`
	Name       string                        `gorm:"size:128;not null;comment:菜单名称" json:"name"`
	Path       string                        `gorm:"size:255;comment:前端路由path" json:"path"`
	Component  string                        `gorm:"size:255;comment:前端组件地址" json:"component"`
	Meta       `json:"meta" gorm:"embedded"` // embedded:GORM 嵌入字段（内嵌结构体）,把 Meta 的字段平铺到menus单表，不做外键关联，数据库依然是一张菜单表。
	Type       int8                          `gorm:"not null;comment:类型 1目录 2菜单 3按钮" json:"type"`
	Permission string                        `gorm:"size:128;comment:前端权限标识" json:"permission"`
	Sort       int                           `gorm:"default:0;comment:排序" json:"sort"`
	Status     int8                          `gorm:"default:1;comment:状态 1启用 0禁用" json:"status"`
}

/*
角色菜单表
*/
type RoleMenuModel struct {
	ID     uint `gorm:"primary_key" json:"id"`
	RoleID uint `gorm:"not null;uniqueIndex:uk_role_menu;comment:角色id" json:"roleId"`
	MenuID uint `gorm:"not null;uniqueIndex:uk_role_menu;comment:菜单id" json:"menuId"`
}

/*
api资源表
*/
type ApiModel struct {
	BaseModel
	Name   string `gorm:"size:32;comment:接口名称" json:"name"`
	Path   string `gorm:"size:255;not null;uniqueIndex:uk_api_path_method;comment:接口路由" json:"path"`
	Method string `gorm:"size:16;not null;uniqueIndex:uk_api_path_method;comment:请求方式" json:"method"`
	Status int8   `gorm:"default:1;comment:状态 1启用 0禁用" json:"status"`
	Group  string `gorm:"size:64;comment:分组" json:"group"`
}
