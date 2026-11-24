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
func InitCasbin() *casbin.CachedEnforcer {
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
m = g(r.sub, p.sub) && r.obj == p.obj && r.act == p.act`

	md, err := model.NewModelFromString(casbinModel)
	if err != nil {
		logrus.Errorf("casbin模型加载失败: %v", err)
		return nil
	}
	e, err := casbin.NewCachedEnforcer(md, adp)
	if err != nil {
		logrus.Errorf("casbin CachedEnforcer创建失败：%v", err)
		return nil
	}
	e.SetExpireTime(60 * 60)
	_ = e.LoadPolicy()
	return e
}
