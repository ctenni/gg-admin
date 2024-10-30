package sysuserservicelogic

import (
	"context"
	"encoding/json"
	"gg-admin/common/errorx"
	"gg-admin/common/jwtTool"
	"gg-admin/rpc/sys/gen/query"
	"gg-admin/rpc/sys/model"
	"github.com/jinzhu/copier"
	"github.com/zeromicro/go-zero/core/logc"
	"gorm.io/gorm"
	"io"
	"net/http"
	"time"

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
	resp = &sysclient.LoginXcxResp{
		SysUserInfo: &sysclient.SysUserInfo{},
	}
	m := query.SysUser
	//q := m.WithContext(l.ctx)

	//根据code获取用户UserMiniProgramInfo
	umpi, err := GetUserMiniProgramInfoOpenID(in.Code, l.svcCtx.Config.MiniProgram.AppID, l.svcCtx.Config.MiniProgram.AppSecret)
	if err != nil || umpi == nil || umpi.OpenID == "" {
		l.Logger.Errorf("根据code获取用户信息失败,code:%v,ERR:%+v", in.Code, err)
		return
	}
	//根据openID和sysType获取用户信息
	openIDUser, err := m.Where(m.OpenID.Eq(umpi.OpenID), m.SysType.Eq(in.SysType)).First()
	l.Logger.Debugf("根据openID获取SysUser用户信息,openID:%v,openIDUser:%+v", umpi.OpenID, openIDUser)
	now := time.Now()
	if err != nil {
		logc.Errorf(l.ctx, "根据openID获取SysUser用户信息失败,openID:%v,ERR:%+v", umpi.OpenID, err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	} else if openIDUser.ID <= 0 {
		//如果数据库中不存在
		//新增用户
		openIDUser.OpenID = umpi.OpenID
		openIDUser.SysType = in.SysType
		openIDUser.UnionID = umpi.UnionID
		openIDUser.SessionKey = umpi.SessionKey
		openIDUser.LoginTime = &now

		err1 := m.Create(openIDUser)
		if err1 != nil {
			l.Logger.Errorf("创建SysUser用户失败,openIDUser:%+v,ERR:%+v", openIDUser, err)
			logc.Errorf(l.ctx, "创建SysUser用户失败,%+v", err1)
			err = errorx.DB_OPERATE_C_ERROR
			return
		}
	} else {
		//更新是否首次登录=2
		//更新session_key
		openIDUser.IsFirstLogin = 2
		openIDUser.LoginTime = &now
		_, err1 := m.Select(m.IsFirstLogin, m.LoginTime).Where(m.ID.Eq(openIDUser.ID)).Updates(openIDUser)
		if err1 != nil {
			logc.Errorf(l.ctx, "更新SysUser用户失败,%+v", err)
			err = errorx.DB_OPERATE_U_ERROR
			return
		}
	}
	//

	//生成token
	accessSecret := l.svcCtx.Config.JWT.AccessSecret
	accessExpire := l.svcCtx.Config.JWT.AccessExpire
	//slog.Info("", "accessSecret", accessSecret, "accessExpire", accessExpire)

	//设置token中用户信息
	userJwtInfo := &jwtTool.UserJwtInfo{}
	//获取用户关联租户信息
	userTenantQ := query.SysUserTenant
	sysUserTenant, err := userTenantQ.Preload(userTenantQ.SysTenant).Where(userTenantQ.UserID.Eq(openIDUser.ID)).First()
	if err != nil && err != gorm.ErrRecordNotFound {
		logc.Errorf(l.ctx, "获取用户关联租户信息失败,ERR:%+v", err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	userJwtInfo.TenantID = sysUserTenant.SysTenant.ID
	userJwtInfo.TenantName = sysUserTenant.SysTenant.Name

	copier.Copy(userJwtInfo, openIDUser)

	nowDuration := time.Now().Unix()
	token, err := jwtTool.GetJwtToken(accessSecret, nowDuration, accessExpire, userJwtInfo, "userId", openIDUser.ID)
	if err != nil {
		err = errorx.LOGIN_JWT_CREATE_ERROR // xerr.NewErrCode(xerr.LOGIN_JWT_CREATE_ERROR)
		return
	}
	resp.AccessToken = token
	if accessExpire <= 0 {
		//resp.AccessExpire = accessExpire
		//resp.RefreshAfter = accessExpire
	} else {
		resp.AccessExpire = nowDuration + accessExpire
		resp.RefreshAfter = nowDuration + accessExpire/2
	}
	//获取用户信息
	copier.Copy(resp.SysUserInfo, openIDUser.SysUserInfo)

	return
}

/*
通过code获取openID、unionID
*/
func GetUserMiniProgramInfoOpenID(code string, appID string, secret string) (umpi *model.SysUserMiniProgramInfo, err error) {
	umpi = &model.SysUserMiniProgramInfo{}
	// 使用http.Get下载图片
	url := "https://api.weixin.qq.com/sns/jscode2session?appid=" + appID + "&secret=" + secret + "&js_code=" + code + "&grant_type=authorization_code"

	resp, err := http.Get(url)
	if err != nil {
		logx.Error(err)
		err = errorx.LOGIN_MINIPROGRAM_HTTP_REQUEST_ERROR
		return
	}
	defer resp.Body.Close()
	bytes, err := io.ReadAll(resp.Body)
	if err != nil {
		logx.Error(err)
		err = errorx.LOGIN_MINIPROGRAM_HTTP_RESPSONE_PARSE_ERROR
		return
	}
	err = json.Unmarshal(bytes, umpi)
	if err != nil {
		logx.Error(err)
		err = errorx.LOGIN_MINIPROGRAM_HTTP_RESPSONE_PARSE_ERROR
		return
	} else if umpi.ErrCode != 0 {
		logx.Error(umpi.ErrCode, umpi.ErrMsg)
		err = errorx.NewCustomError(umpi.ErrCode, "小程序登录异常！")
		return
	}
	return
}
