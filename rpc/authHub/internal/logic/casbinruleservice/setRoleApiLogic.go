package casbinruleservicelogic

import (
	"context"
	"fmt"
	"gg-admin/common/errorx"
	"github.com/casbin/casbin/v2"
	gormadapter "github.com/casbin/gorm-adapter/v3"

	"gg-admin/rpc/authHub/internal/svc"
	"gg-admin/rpc/authHub/pb/authHubClient"

	"github.com/zeromicro/go-zero/core/logx"
)

type SetRoleApiLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSetRoleApiLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetRoleApiLogic {
	return &SetRoleApiLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 设置角色api
func (l *SetRoleApiLogic) SetRoleApi(in *authHubClient.SetSysRoleApiReq) (resp *authHubClient.SetSysRoleApiResp, err error) {
	resp = &authHubClient.SetSysRoleApiResp{}
	tenantId := fmt.Sprintf("%v", in.TenantID)
	roleId := fmt.Sprintf("%d", in.RoleID)
	l.Logger.Debugf("SetRoleApiLogic SetRoleApi 获取角色的api权限列表 tenantId:%v,roleId:%v", tenantId, roleId)

	err = l.svcCtx.CasbinRBAC.GetAdapter().(*gormadapter.Adapter).Transaction(l.svcCtx.CasbinRBAC, func(e casbin.IEnforcer) error {
		//设置g数据
		//目前只考虑租户下的角色 api控制 g的v0不设置值
		_, err1 := e.AddGroupingPolicy("", tenantId, roleId)
		if err1 != nil {
			l.Logger.Errorf("SetRoleApiLogic SetRoleApi 添加角色分组失败 ERR:%v", err1)
			return err1
		}
		//清空p数据
		e.RemoveFilteredPolicy(0, tenantId, roleId)
		//设置p数据
		rules := [][]string{}
		for _, api := range in.RbacApis {
			rules = append(rules, []string{tenantId, roleId, api.Path, api.Method})
		}
		_, err1 = e.AddPolicies(rules)
		if err1 != nil {
			l.Logger.Errorf("SetRoleApiLogic SetRoleApi 添加角色分组失败 ERR:%v", err1)
			return err1
		}
		return nil
	})
	if err != nil {
		l.Logger.Errorf("SetRoleApiLogic SetRoleApi 设置角色api权限失败 ERR:%v", err)
		err = errorx.DB_OPERATE_U_ERROR
		return
	}
	return
}
