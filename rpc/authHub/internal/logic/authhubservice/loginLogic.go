package authhubservicelogic

import (
	"context"
	"fmt"
	"gg-admin/common/errorx"
	"gg-admin/common/jwtTool"
	"gg-admin/common/tool/encryptTool"
	"gg-admin/rpc/authHub/gen/query"
	"gg-admin/rpc/authHub/internal/svc"
	"gg-admin/rpc/authHub/model"
	"gg-admin/rpc/authHub/pb/authHubClient"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"gorm.io/gorm"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

type LoginLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 登录
func (l *LoginLogic) Login(in *authHubClient.SysUserLoginReq) (resp *authHubClient.SysUserLoginResp, err error) {
	resp = &authHubClient.SysUserLoginResp{}

	//校验验证码
	redisCaptchaVal, err := l.svcCtx.CustomRedis.Redis.Get("gg-admin:login:captchaId:" + in.CaptchaId)
	if err == redis.Nil || len(redisCaptchaVal) <= 0 {
		err = errorx.LOGIN_CAPTCHA_NO_EXIST_ERROR
		return
	} else {
		//删除redis中的验证码
		l.svcCtx.CustomRedis.Redis.Del("gg-admin:login:captchaId:" + in.CaptchaId)
	}
	if in.CaptchaVal != redisCaptchaVal {
		err = errorx.LOGIN_CAPTCHA_ERROR
		return
	}

	//检查用户是否存在
	qm := query.SysUser
	mobileUser, err := qm.Where(qm.Mobile.Eq(in.Mobile)).Preload(qm.SysUserInfo).First()
	if err != nil && err != gorm.ErrRecordNotFound {
		l.Logger.Errorf("根据手机号查询用户失败 ERR:%v", err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	if err == gorm.ErrRecordNotFound || mobileUser.ID == 0 {
		l.Logger.Errorf("根据手机号查询用户,账号不存在!")
		err = errorx.LOGIN_USERNAME_PASSWORD_ERROR
		return
	}
	//判断用户是否被分配角色
	if mobileUser.RoleID == 0 {
		l.Logger.Errorf("用户未分配角色!:%+v", in)
		err = errorx.LOGIN_USER_ROLE_NOT_EXIST_ERROR
		return
	}
	//判断账号是否被禁用
	if mobileUser.Status == model.UserStatusFrozen {
		l.Logger.Errorf("账号被禁用!:%+v", in)
		err = errorx.LOGIN_USER_STATUS_FROZEN_ERROR
		return
	}

	//密码校验
	pwdMwStr := in.Mobile + in.Password + "gg-admin" + fmt.Sprintf("%d", in.SysType)
	//in.Password = tool.Md5ByString(pwdMwStr)
	ok := encryptTool.BcryptashCheckPassword(pwdMwStr, mobileUser.Password)
	if !ok {
		l.Logger.Errorf("账号密码错误!:%+v", in)
		err = errorx.LOGIN_USERNAME_PASSWORD_ERROR
		return
	} else {
		now := time.Now().Unix()

		err = query.Q.Transaction(func(tx *query.Query) error {

			//记录用户token,获取token表的id，将其存入jwtinfo中
			qmSysUserToken := query.SysUserToken
			context.WithValue(l.ctx, "tenantID", mobileUser.ID)
			qmSysUserTokenDo := qmSysUserToken.WithContext(l.ctx)
			sysUserToken := model.SysUserToken{}
			sysUserToken.TenantID = mobileUser.TenantID
			sysUserToken.UserID = mobileUser.ID
			//sysUserToken.Token = tokenStr
			//sysUserToken.Iat = now
			err1 := qmSysUserTokenDo.Create(&sysUserToken)
			if err1 != nil {
				l.Logger.Errorf("记录用户token失败!:%+v", err1)
				err = errorx.LOGIN_JWT_CREATE_ERROR
				return err
			}

			//生成token
			accessSecret := l.svcCtx.Config.JwtAuth.AccessSecret
			accessExpire := l.svcCtx.Config.JwtAuth.AccessExpire
			issuser := l.svcCtx.Config.JwtAuth.Issuer
			//slog.Info("", "accessSecret", accessSecret, "accessExpire", accessExpire)

			userJwtInfo := &jwtTool.UserJwtInfo{}
			userJwtInfo.TokenID = sysUserToken.ID
			userJwtInfo.ID = mobileUser.ID
			userJwtInfo.SysType = mobileUser.SysType
			userJwtInfo.Status = mobileUser.Status
			userJwtInfo.RoleID = mobileUser.RoleID
			userJwtInfo.TenantID = mobileUser.TenantID
			if mobileUser.SysUserInfo != nil {
				userJwtInfo.Nickname = mobileUser.SysUserInfo.Nickname
				userJwtInfo.Avatar = mobileUser.SysUserInfo.Avatar
			}

			tokenStr, err1 := jwtTool.GetJwtToken(accessSecret, issuser, now, accessExpire, userJwtInfo)
			if err1 != nil {
				err = errorx.LOGIN_JWT_CREATE_ERROR // xerr.NewErrCode(xerr.LOGIN_JWT_CREATE_ERROR)
				return err
			}
			resp.AccessToken = tokenStr
			resp.AccessExpire = now + accessExpire
			if accessExpire <= 0 {
				//resp.AccessExpire = accessExpire
				//resp.RefreshAfter = accessExpire
			} else {
				resp.AccessExpire = now + accessExpire
				//resp.RefreshAfter = now + accessExpire/2
			}
			//更新登录成功token到token表中

			sysUserToken.Token = tokenStr
			sysUserToken.Exp = now
			sysUserToken.Exp = resp.AccessExpire
			_, err1 = qmSysUserTokenDo.Updates(&sysUserToken)
			if err1 != nil {
				l.Logger.Errorf("更新登录成功token到token表中失败，err:%v", err1)
				err = errorx.LOGIN_JWT_CREATE_ERROR
				return err
			}

			return nil
		})
		if err != nil {
			l.Logger.Errorf("生成token异常，err:%v", err)
			return nil, err
		}

		return
	}
}
