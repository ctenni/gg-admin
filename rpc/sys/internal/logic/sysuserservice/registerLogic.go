package sysuserservicelogic

import (
	"context"
	"fmt"
	"gg-admin/common/errorx"
	"gg-admin/common/jwtTool"
	"gg-admin/common/tool/encryptTool"
	"gg-admin/rpc/sys/gen/query"
	"gg-admin/rpc/sys/model"
	"github.com/jinzhu/copier"
	"time"

	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/pb/sysclient"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

type RegisterLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 注册
func (l *RegisterLogic) Register(in *sysclient.RegisterReq) (resp *sysclient.RegisterResp, err error) {
	resp = &sysclient.RegisterResp{}
	l.Logger.Debugf("l.ctx:%+v", l.ctx.Value("tenantID"))
	u := query.SysUser
	u.WithContext(l.ctx)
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

	//根据 手机号+sysType 查询用户
	//mobleUser := &model.SysUser{}
	//mobleUser.Mobile = in.Mobile
	//mobleUser.SysType = in.SysType

	mobileUser, err := u.GetByMobileSysType(in.Mobile, in.SysType)
	if err != nil {
		l.Logger.Errorf("根据手机号查询用户失败 err:%v", err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}

	//db := l.svcCtx.DB.WithContext(l.ctx)
	//rst := db.Model(mobleUser).Where("mobile = ? and sys_type = ?", mobleUser.Mobile, mobleUser.SysType).Find(mobleUser)
	if mobileUser.ID > 0 {
		l.Logger.Errorf("根据手机号查询用户,手机号已存在!")
		err = errorx.REGISTER_MOBILE_EXIST
		return
	}
	//插入数据
	pwdMwStr := in.Mobile + in.Password + "1@59" + fmt.Sprintf("%d", in.SysType)
	//in.Password = tool.Md5ByString(pwdMwStr)
	password, err := encryptTool.BcryptashPassword(pwdMwStr)
	if err != nil {
		l.Logger.Errorf("encryptTool.BcryptashPassword err:%v", err)
		return
	}
	in.Password = password
	newUser := &model.SysUser{}
	_ = copier.Copy(newUser, in)
	err = u.Create(newUser)
	if err != nil {
		l.Logger.Errorf("插入用户失败 err:%v", err)
		err = errorx.DB_OPERATE_C_ERROR
		return
	}

	now := time.Now().Unix()
	//生成token
	accessSecret := l.svcCtx.Config.JWT.AccessSecret
	accessExpire := l.svcCtx.Config.JWT.AccessExpire
	//slog.Info("", "accessSecret", accessSecret, "accessExpire", accessExpire)

	userJwtInfo := &jwtTool.UserJwtInfo{}
	_ = copier.Copy(userJwtInfo, newUser)

	tokenStr, err := jwtTool.GetJwtToken(accessSecret, now, accessExpire, userJwtInfo, "userId", newUser.ID)
	resp.AccessToken = tokenStr
	resp.AccessExpire = now + accessExpire
	if accessExpire <= 0 {
		//resp.AccessExpire = accessExpire
		//resp.RefreshAfter = accessExpire
	} else {
		resp.AccessExpire = now + accessExpire
		//resp.RefreshAfter = now + accessExpire/2
	}

	return
}
