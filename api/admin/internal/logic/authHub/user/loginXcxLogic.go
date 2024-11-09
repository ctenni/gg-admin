package user

import (
	"context"
	"gg-admin/rpc/authHub/pb/authHubClient"
	"github.com/jinzhu/copier"

	"gg-admin/api/admin/internal/svc"
	"gg-admin/api/admin/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type LoginXcxLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// xcx login
func NewLoginXcxLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginXcxLogic {
	return &LoginXcxLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LoginXcxLogic) LoginXcx(req *types.LoginXcxReq) (resp *types.LoginXcxResp, err error) {
	resp = &types.LoginXcxResp{}
	gReq := &authHubClient.LoginXcxReq{}
	copier.Copy(gReq, req)
	loginResp, err := l.svcCtx.AuthHubService.LoginXcx(l.ctx, gReq)
	if err != nil {
		l.Logger.Errorf("xcx login failed, ERR:%v", err)
		return
	}
	copier.Copy(resp, loginResp)

	return
}
