package core

import (
	"ServeGin/internal/global"

	"github.com/casbin/casbin/v3"
	"github.com/casbin/casbin/v3/model"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"github.com/sirupsen/logrus"
)

/*
Casbin初始化
*/
func InitCasbin() *casbin.SyncedEnforcer {
	adp, err := gormadapter.NewAdapterByDB(global.DB)
	if err != nil {
		logrus.Errorf("casbin adapter创建失败：%v", err)
		return nil
	}
	// mode.pml文件
	casbinModel := `
[request_definition]
r = sub, obj, act

[policy_definition]
p = sub, obj, act

[role_definition]
g = _, _

[policy_effect]
e = some(where (p.eft == allow))

[matchers]
m = r.sub == p.sub && r.obj == p.obj && r.act == p.act`

	md, err := model.NewModelFromString(casbinModel)
	if err != nil {
		logrus.Errorf("casbin模型加载失败: %v", err)
		return nil
	}
	e, err := casbin.NewSyncedEnforcer(md, adp)
	if err != nil {
		logrus.Errorf("casbin SyncedEnforcer创建失败：%v", err)
		return nil
	}
	err = e.LoadPolicy()
	if err != nil {
		logrus.Errorf("casbin 策略加载失败: %v", err)
	}
	return e
}
