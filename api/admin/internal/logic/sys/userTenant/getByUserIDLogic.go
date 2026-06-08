package userTenant

import (
	"context"

	"gg-admin/api/admin/internal/svc"
	"gg-admin/api/admin/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetByUserIDLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 通过userID获取用户租户关联
func NewGetByUserIDLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetByUserIDLogic {
	return &GetByUserIDLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetByUserIDLogic) GetByUserID(req *types.SysUserTenantGetByUserIDReq) (resp *types.SysUserTenantGetByUserIDResp, err error) {
	// todo: add your logic here and delete this line

	return
}
