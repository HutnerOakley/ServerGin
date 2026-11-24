package models

/*
角色表
*/
type RoleModel struct {
	BaseModel
	Name   string `gorm:"size:64;not null;uniqueIndex;comment:角色标识名" json:"name"`
	Title  string `gorm:"size:32;comment:名称" json:"title"`
	Desc   string `gorm:"size:64;comment:描述" json:"desc"`
	Sort   int    `gorm:"default:0;comment:排序" json:"sort"`
	Status int8   `gorm:"default:1;comment:状态 1启用 0禁用" json:"status"`
}

/*
用户角色表
*/
type UserRoleModel struct {
	ID     uint `gorm:"primary_key" json:"id"`
	UserID uint `gorm:"not null;uniqueIndex:uk_user_role" json:"userId"`
	RoleID uint `gorm:"not null;uniqueIndex:uk_user_role" json:"roleId"`
}
