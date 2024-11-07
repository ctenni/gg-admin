package user

import (
	"context"
	"gg-admin/api/admin/internal/svc"
	"gg-admin/api/admin/internal/types"
	"gg-admin/rpc/userAuth/pb/userAuthClient"
	"github.com/jinzhu/copier"

	"github.com/zeromicro/go-zero/core/logx"
)

type LoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// login
func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LoginLogic) Login(req *types.LoginReq) (resp *types.LoginResp, err error) {
	resp = &types.LoginResp{}
	gReq := &userAuthClient.SysUserLoginReq{}
	_ = copier.Copy(gReq, req)
	loginResp, err := l.svcCtx.UserAuthService.Login(l.ctx, gReq)
	if err != nil {
		logx.Error(err)
		return
	}
	_ = copier.Copy(resp, loginResp)
	//把能访问的url存在在redis，在middleware中校验
	//key := "gg-admin:admin:user-url:token:" + strconv.FormatInt(resp.UserInfo.UserID, 10)
	//err = l.svcCtx.CustomRedis.Set(key, strings.Join(resp.UserInfo.ApiUrls, ","))
	if err != nil {
		l.Logger.Errorf("设置用户：%s,权限到redis异常: %+v", loginResp.SysUserInfo.Nickname, err)
	}

	//清除apiUrls
	//resp.UserInfo.ApiUrls = nil
	return
}
