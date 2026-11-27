package rbac_ser

import (
	"ServeGin/internal/global"
	"ServeGin/internal/models"
	"ServeGin/internal/service/api_ser"
	"context"
	"strconv"

	gormadapter "github.com/casbin/gorm-adapter/v3"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

/*
角色-api权限分配处理
*/

/*
获取角色已有的api权限
*/
func (p *PermissionService) GetRolePermission(ctx context.Context, roleId uint) ([]uint, error) {
	var apiIDs []uint

	var role models.RoleModel
	if err := global.DB.WithContext(ctx).Take(&role, roleId).Error; err != nil {
		return nil, err
	}

	// 把casbin_rule 和 api_models关联查询
	sub := strconv.FormatUint(uint64(roleId), 10)
	err := global.DB.WithContext(ctx).
		Model(&models.ApiModel{}).
		Table("api_models AS a").
		Select("a.id").
		Joins("INNER JOIN casbin_rule AS p ON a.path = p.v1 AND a.method = p.v2").
		Where("p.ptype = ? AND p.v0 = ? AND a.is_deleted IS NULL", "p", sub).
		Group("a.id").
		Scan(&apiIDs).Error

	return apiIDs, err
}

/*
修改角色对应的api权限
*/
func (p *PermissionService) UpdateRolePermission(ctx context.Context, roleId uint, apiIds []uint) error {
	var role models.RoleModel
	if err := global.DB.WithContext(ctx).Take(&role, roleId).Error; err != nil {
		return err
	}

	// 查询可用的api资源,调用ApiService
	apiService := api_ser.NewApiService()
	apis, err := apiService.GetEnabledListApi(ctx, apiIds)
	if err != nil {
		return err
	}
	sub := strconv.FormatUint(uint64(roleId), 10)

	// 事务内替换全部授权策略
	err = global.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {

		// 删除旧策略
		if err := tx.Where(
			"ptype = ? AND v0 = ?", "p", sub,
		).Delete(&gormadapter.CasbinRule{}).Error; err != nil {
			return err
		}

		// 空列表表示清空所有权限,直接返回
		if len(apis) == 0 {
			return nil
		}

		// 批量创建新策略
		rules := make([]gormadapter.CasbinRule, 0, len(apis))
		for _, api := range apis {
			rules = append(rules, gormadapter.CasbinRule{
				Ptype: "p", // Casbin 策略类型：p 表示 policy (权限策略)，g 表示 group (角色继承)
				V0:    sub,
				V1:    api.Path,
				V2:    api.Method,
			})
		}
		return tx.Create(&rules).Error
	})
	if err != nil {
		return err
	}
	// 数据库提交成功，同步内存（弱一致性兜底）,刷新casbin内存策略
	// 注意：一定要判断 LoadPolicy 的返回错误，失败时绝对不能 return err，只能告警
	if err := global.Casbin.LoadPolicy(); err != nil {
		logrus.Errorf("[严重告警] 权限修改已成功，但Casbin内存策略加载失败，需人工介入! roleID:%d err:%v", roleId, err)
	}

	return nil
}
