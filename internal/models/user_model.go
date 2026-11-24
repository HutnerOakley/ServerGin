package models

type UserModel struct {
	BaseModel
	UserName string `gorm:"size:16" json:"username"`
	NickName string `gorm:"size:32" json:"nickname"`
	Password string `gorm:"size:64" json:"-"`
}
