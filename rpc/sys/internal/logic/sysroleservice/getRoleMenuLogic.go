package sysroleservicelogic

import (
	"context"

	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/pb/sysclient"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetRoleMenuLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetRoleMenuLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetRoleMenuLogic {
	return &GetRoleMenuLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取角色菜单
func (l *GetRoleMenuLogic) GetRoleMenu(in *sysclient.GetRoleMenuReq) (resp *sysclient.GetRoleMenuResp, err error) {
	resp = &sysclient.GetRoleMenuResp{}
	return
}
