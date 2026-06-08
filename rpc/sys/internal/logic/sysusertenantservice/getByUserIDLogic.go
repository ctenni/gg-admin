package sysusertenantservicelogic

import (
	"context"

	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/pb/sysclient"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetByUserIDLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetByUserIDLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetByUserIDLogic {
	return &GetByUserIDLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetByUserIDLogic) GetByUserID(in *sysclient.SysUserTenantGetByUserIDReq) (resp *sysclient.SysUserTenantGetByUserIDReply, err error) {
	resp = &sysclient.SysUserTenantGetByUserIDReply{}

	return
}
