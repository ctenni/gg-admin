package sysroleservicelogic

import (
	"context"
	"gg-admin/common/errorx"
	"gg-admin/rpc/sys/gen/query"
	"github.com/jinzhu/copier"

	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/pb/sysclient"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetRoleListByTenantIdLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetRoleListByTenantIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetRoleListByTenantIdLogic {
	return &GetRoleListByTenantIdLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 根据tenantId获取角色列表
func (l *GetRoleListByTenantIdLogic) GetRoleListByTenantId(in *sysclient.SysRoleGetListByTenantIdReq) (resp *sysclient.SysRoleGetListByTenantIdResp, err error) {
	resp = &sysclient.SysRoleGetListByTenantIdResp{}
	qm := query.SysRole
	do := qm.WithContext(l.ctx)

	sysRoles, err := do.Where(qm.TenantID.Eq(in.TenantId)).Find()
	if err != nil {
		l.Logger.Errorf("GetRoleListByTenantIdLogic GetRoleListByTenantId,获取角色列表失败: ERR:%v", err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	copier.Copy(&resp.List, sysRoles)
	return
}
