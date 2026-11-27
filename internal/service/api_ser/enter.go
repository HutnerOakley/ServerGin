package api_ser

import (
	"ServeGin/internal/global"
	"ServeGin/internal/models"
	"ServeGin/internal/service"
	"context"
	"errors"

	"github.com/casbin/casbin/v3"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

/*
api资源
*/
type ApiService struct {
}

/*
创建ApiService实例
*/
func NewApiService() *ApiService {
	return &ApiService{}
}

/*
新增api资源
*/
func (s *ApiService) CreateApi(ctx context.Context, name, path, method, group string) error {

	var count int64
	// 校验path+method是否重复
	err := global.DB.WithContext(ctx).Model(&models.ApiModel{}).Where("path= ? AND method = ?", path, method).Count(&count).Error
	if err != nil {
		return err
	}
	if count > 0 {
		return errors.New("该路由+请求方式已存在")
	}
	// 插入数据
	err = global.DB.WithContext(ctx).Create(&models.ApiModel{
		Name:   name,
		Path:   path,
		Method: method,
		Group:  group,
	}).Error
	return err
}

/*
更新api资源
path、method不允许修改
*/
func (s *ApiService) UpdateApi(ctx context.Context, id uint, name, group *string, status *int8) error {
	var api models.ApiModel
	err := global.DB.WithContext(ctx).Take(&api, id).Error
	if err != nil {
		return err
	}

	// 构造更新map，只把非nil的赛进去
	updates := make(map[string]any, 3)
	if name != nil {
		updates["name"] = *name
	}
	if group != nil {
		updates["group"] = *group
	}
	if status != nil {
		if *status != service.StatusDisabled && *status != service.StatusEnabled {
			return errors.New("status取值非法，仅支持0或1")
		}
		updates["status"] = *status
	}
	// 没有任何字段需要更新，直接返回，避免空update sql
	if len(updates) == 0 {
		return nil
	}

	err = global.DB.WithContext(ctx).Model(&api).Updates(updates).Error
	return err
}

/*
删除api资源
软删除，同步清理casbin所有该path+method策略
*/
func (s *ApiService) DeleteApi(ctx context.Context, id uint) error {
	// 闭包事务，自动 Commit / Rollback
	err := global.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var api models.ApiModel
		// 查询不到事务回滚
		if err := tx.First(&api, id).Error; err != nil {
			return err
		}
		// 软删除api
		if err := tx.Delete(&api).Error; err != nil {
			return err
		}

		// 用 tx 创建一个只存在于本事务的临时适配器
		txAdapter, err := gormadapter.NewAdapterByDB(tx)
		if err != nil {
			return err
		}

		// 基于临时适配器构建一个临时 Enforcer
		txEnforcer, err := casbin.NewEnforcer(global.Casbin.GetModel(), txAdapter)
		if err != nil {
			return err
		}
		// 调用原生API删除策略，表结构由 Casbin 自己解析
		// Casbin Model定义: p = sub, obj, act 索引为1
		if _, err := txEnforcer.RemoveFilteredPolicy(1, api.Path, api.Method); err != nil {
			return err
		}
		return nil // 提交事务
	})
	if err != nil {
		return err
	}

	//  事务成功后，同步全局 Enforcer 的内存策略
	if err := global.Casbin.LoadPolicy(); err != nil {
		logrus.Errorf("事务已提交，但重新加载Casbin策略失败: %v", err)
	}
	return nil
}

/*
获取api资源详细信息
*/
func (s *ApiService) GetApiById(ctx context.Context, id uint) (*models.ApiModel, error) {
	var api models.ApiModel

	if err := global.DB.WithContext(ctx).Take(&api, id).Error; err != nil {
		return nil, err
	}

	return &api, nil
}

/*
获取api资源列表
*/
func (s *ApiService) ListApi(ctx context.Context) ([]models.ApiModel, error) {
	var apiList []models.ApiModel
	// 查询状态启用、未删除的api
	err := global.DB.WithContext(ctx).Where("status = ?", service.StatusEnabled).Find(&apiList).Error
	return apiList, err
}

/*
根据ID查询可用的api资源
*/
func (s *ApiService) GetEnabledListApi(ctx context.Context, ids []uint) ([]models.ApiModel, error) {

	var apiList []models.ApiModel
	err := global.DB.WithContext(ctx).Where("id IN ? AND status = ?", ids, service.StatusEnabled).Find(&apiList).Error
	return apiList, err
}
