package casbinruleservicelogic

import (
	"context"
	"fmt"
	"gg-admin/common/errorx"

	"gg-admin/rpc/authHub/internal/svc"
	"gg-admin/rpc/authHub/pb/authHubClient"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetRoleApiLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetRoleApiLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetRoleApiLogic {
	return &GetRoleApiLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取角色的api权限列表
func (l *GetRoleApiLogic) GetRoleApi(in *authHubClient.SysRoleGetApiReq) (resp *authHubClient.SysRoleGetApiResp, err error) {
	resp = &authHubClient.SysRoleGetApiResp{
		RbacApis: []*authHubClient.RbacApi{},
	}

	//根据tenantId roleId 获取所拥有的api权限列表
	tenantId := fmt.Sprintf("%v", in.TenantID)
	roleId := fmt.Sprintf("%d", in.RoleID)
	l.Logger.Debugf("SetRoleApiLogic SetRoleApi 获取角色的api权限列表 tenantId:%v,roleId:%v", tenantId, roleId)

	policys, err := l.svcCtx.CasbinRBAC.GetFilteredPolicy(0, tenantId, roleId)
	if err != nil {
		l.Logger.Errorf("GetRoleApiLogic GetRoleApi 获取角色的api权限列表失败 ERR:%v", err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	for _, p := range policys {
		ra := &authHubClient.RbacApi{}
		for i, s := range p {
			switch i {
			case 2:
				ra.Path = s
			case 3:
				ra.Method = s
			}
		}
		resp.RbacApis = append(resp.RbacApis, ra)
	}
	return
}
