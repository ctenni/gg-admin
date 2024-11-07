package user

import (
	"context"
	"gg-admin/rpc/userAuth/pb/userAuthClient"
	"github.com/jinzhu/copier"

	"gg-admin/api/admin/internal/svc"
	"gg-admin/api/admin/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type RegisterLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 注册
func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RegisterLogic) Register(req *types.RegisterReq) (resp *types.RegisterResp, err error) {
	resp = &types.RegisterResp{}
	gReq := &userAuthClient.RegisterReq{}
	_ = copier.Copy(gReq, req)
	registerResp, err := l.svcCtx.UserAuthService.Register(l.ctx, gReq)
	if err != nil {
		logx.Error(err)
		return
	}
	_ = copier.Copy(resp, registerResp)
	return
}
