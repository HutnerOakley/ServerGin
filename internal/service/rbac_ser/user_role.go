package rbac_ser

import (
	"ServeGin/internal/global"
	"ServeGin/internal/models"
	"ServeGin/internal/service/role_ser"
	"ServeGin/internal/service/user_ser"
	"context"
	"errors"

	"gorm.io/gorm"
)

/*
用户-角色分配处理
*/

/*
获取用户对应的角色
*/
func (p *PermissionService) GetRoleIDs(ctx context.Context, userId uint) ([]uint, error) {

	// 校验用户是否存在
	userSer := user_ser.NewUserService()
	if _, err := userSer.GetUser(ctx, userId); err != nil {
		return nil, err
	}

	var roleIds []uint
	// 查询用户对应的角色ids(角色存在的)
	err := global.DB.WithContext(ctx).Model(&models.UserRoleModel{}).Joins("INNER JOIN role_models r ON user_role_models.role_id=r.id").
		Select("user_role_models.role_id").Where("user_role_models.user_id=? AND r.is_deleted IS NULL", userId).Scan(&roleIds).Error
	if err != nil {
		return nil, err
	}
	return roleIds, nil
}

/*
用户分配角色
*/
func (p *PermissionService) AssignUserRole(ctx context.Context, userId uint, roleIds []uint) error {

	// 校验用户是否存在
	userSer := user_ser.NewUserService()
	if _, err := userSer.GetUser(ctx, userId); err != nil {
		return err
	}

	// 校验roleIds是否为合法角色
	roleSer := role_ser.NewRoleService()
	roleList, errs := roleSer.GetValidListRole(ctx, roleIds)
	if errs != nil {
		return errs
	}

	// 校验传入的roleIds是否全部有效
	if len(roleList) != len(roleIds) {
		return errors.New("包含无效、被删除或禁用的角色，请重试")
	}

	// 开启事务，先删后插入
	err := global.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 删除该用户的所有角色关联
		if err := tx.Where("user_id=?", userId).Delete(&models.UserRoleModel{}).Error; err != nil {
			return err
		}

		// 如果空列表表示清空该用户所有角色，直接返回
		if len(roleList) == 0 {
			return nil
		}

		// 批量组装插入
		uerRoles := make([]models.UserRoleModel, 0, len(roleList)) // 预分配容量，性能更好
		for _, r := range roleList {
			uerRoles = append(uerRoles, models.UserRoleModel{
				UserID: userId,
				RoleID: r.ID,
			})
		}

		return tx.Create(&uerRoles).Error
	})
	return err
}
