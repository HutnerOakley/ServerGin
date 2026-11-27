package role_ser

import (
	"ServeGin/internal/global"
	"ServeGin/internal/models"
	"ServeGin/internal/service"
	"context"
	"errors"
	"strconv"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

/*
角色
*/
type RoleService struct {
}

func NewRoleService() *RoleService {
	return &RoleService{}
}

/*
创建角色
*/
func (r *RoleService) CreateRole(ctx context.Context, name, title, desc string, sort int) error {

	// 校验name是否存在
	var count int64
	err := global.DB.WithContext(ctx).Model(&models.RoleModel{}).Where("name = ?", name).Count(&count).Error
	if err != nil {
		return err
	}
	if count > 0 {
		return errors.New("角色标识name已存在")
	}

	err = global.DB.WithContext(ctx).Create(&models.RoleModel{
		Name:  name,
		Title: title,
		Desc:  desc,
		Sort:  sort,
	}).Error
	return err
}

/*
修改角色
Name（角色标识）禁止修改
部分更新
*/
func (r *RoleService) UpdateRole(ctx context.Context, id uint, title, desc *string, sort *int, status *int8) error {

	// 校验role是否存在
	var role models.RoleModel
	if err := global.DB.WithContext(ctx).Take(&role, id).Error; err != nil {
		return err
	}

	// 部分更新
	updates := make(map[string]any, 4)
	if title != nil {
		updates["title"] = *title //取出指针包裹的原始值
	}
	if desc != nil {
		updates["desc"] = *desc
	}
	if sort != nil {
		updates["sort"] = *sort
	}
	if status != nil {
		if *status != service.StatusEnabled && *status != service.StatusDisabled {
			return errors.New("status取值非法，仅支持0或")
		}
		updates["status"] = *status
	}
	// 没有任何字段更新，直接返回
	if len(updates) == 0 {
		return nil
	}

	// 更新
	err := global.DB.WithContext(ctx).Model(&role).Updates(updates).Error
	return err
}

/*
删除角色
*/
func (r *RoleService) DeleteRole(ctx context.Context, id uint) error {

	// 闭包事务
	err := global.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var role models.RoleModel
		if err := tx.Take(&role, id).Error; err != nil {
			return err
		}

		// 1.软删除角色
		if err := tx.Delete(&role).Error; err != nil {
			return err
		}

		// 2.删除user_role中该角色所有关联
		err := tx.Where("role_id = ?", id).Delete(&models.UserRoleModel{}).Error
		if err != nil {
			return err
		}

		return nil
	})

	// 如果事务失败，直接返回
	if err != nil {
		return err
	}

	// 事务成功后，清理casbin下该角色全部策略
	roleIDStr := strconv.FormatUint(uint64(id), 10)
	if _, err := global.Casbin.RemoveFilteredPolicy(0, roleIDStr); err != nil {
		// 记录日志，不阻塞业务，后续考虑补偿
		logrus.Errorf("角色删除成功，但清理Casbin策略失败! roleID:%d err:%v", id, err)
	}

	return nil
}

/*
获取角色详细信息
*/
func (r *RoleService) GetRole(ctx context.Context, id uint) (*models.RoleModel, error) {

	var role models.RoleModel
	err := global.DB.WithContext(ctx).Take(&role, id).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

/*
获取角色列表
*/
func (r *RoleService) ListRole(ctx context.Context, status *int8) ([]models.RoleModel, error) {

	var roleList []models.RoleModel

	// 根据status参数不同,进行对应查询
	db := global.DB.WithContext(ctx).Order("sort desc")
	if status != nil {
		db = db.Where("status = ?", *status)
	}
	err := db.Find(&roleList).Error
	return roleList, err
}

/*
根据ID列表获取有效的角色（存在、未删除、启用状态）
*/
func (r *RoleService) GetValidListRole(ctx context.Context, ids []uint) ([]models.RoleModel, error) {
	var roleList []models.RoleModel
	if len(ids) == 0 {
		return roleList, nil
	}
	err := global.DB.WithContext(ctx).Where("id in (?)", ids).Find(&roleList).Error
	return roleList, err
}
