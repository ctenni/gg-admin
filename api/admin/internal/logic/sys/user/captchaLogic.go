package user

import (
	"context"
	"gg-admin/rpc/userAuth/pb/userAuthClient"
	"github.com/jinzhu/copier"

	"gg-admin/api/admin/internal/svc"
	"gg-admin/api/admin/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CaptchaLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 验证码
func NewCaptchaLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CaptchaLogic {
	return &CaptchaLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CaptchaLogic) Captcha(req *types.CaptchaReq) (resp *types.CaptchaResp, err error) {
	resp = &types.CaptchaResp{}
	in := &userAuthClient.CaptchaReq{}
	rpcCaptchaResp, err := l.svcCtx.UserAuthService.Captcha(l.ctx, in)
	_ = copier.Copy(resp, rpcCaptchaResp)
	return
}
