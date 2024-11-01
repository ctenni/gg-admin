package sysrolebtnservicelogic

import (
	"context"

	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/pb/sysclient"

	"github.com/zeromicro/go-zero/core/logx"
)

type SetRoleBtnLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSetRoleBtnLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetRoleBtnLogic {
	return &SetRoleBtnLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *SetRoleBtnLogic) SetRoleBtn(in *sysclient.SetRoleBtnReq) (resp *sysclient.SetRoleBtnResp, err error) {
	resp = &sysclient.SetRoleBtnResp{}

	return
}
