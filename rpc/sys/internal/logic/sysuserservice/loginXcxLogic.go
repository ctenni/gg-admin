package sysuserservicelogic

import (
	"context"

	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/pb/sysclient"

	"github.com/zeromicro/go-zero/core/logx"
)

type LoginXcxLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewLoginXcxLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginXcxLogic {
	return &LoginXcxLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 小程序登录
func (l *LoginXcxLogic) LoginXcx(in *sysclient.LoginXcxReq) (resp *sysclient.LoginXcxResp, err error) {
	resp = &sysclient.LoginXcxResp{}
	return
}
