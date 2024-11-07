package userauthservicelogic

import (
	"context"
	"encoding/json"
	"gg-admin/common/errorx"
	"gg-admin/common/jwtTool"
	"gg-admin/rpc/userAuth/gen/query"
	"gg-admin/rpc/userAuth/internal/svc"
	"gg-admin/rpc/userAuth/model"
	"gg-admin/rpc/userAuth/pb/userAuthClient"
	"github.com/jinzhu/copier"
	"github.com/zeromicro/go-zero/core/logc"
	"io"
	"net/http"
	"time"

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
func (l *LoginXcxLogic) LoginXcx(in *userAuthClient.LoginXcxReq) (resp *userAuthClient.LoginXcxResp, err error) {
	resp = &userAuthClient.LoginXcxResp{
		SysUserInfo: &userAuthClient.SysUserInfo{},
	}
	qm := query.SysUser
	//q := m.WithContext(l.ctx)

	//根据code获取用户UserMiniProgramInfo
	umpi, err := GetUserMiniProgramInfoOpenID(in.Code, l.svcCtx.Config.MiniProgram.AppID, l.svcCtx.Config.MiniProgram.AppSecret)
	if err != nil || umpi == nil || umpi.OpenID == "" {
		l.Logger.Errorf("根据code获取用户信息失败,code:%v,ERR:%+v", in.Code, err)
		return
	}
	//根据openID和sysType获取用户信息
	openIDUser, err := qm.Where(qm.OpenID.Eq(umpi.OpenID), qm.SysType.Eq(in.SysType)).Preload(qm.SysUserInfo).First()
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

		err1 := qm.Create(openIDUser)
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
		_, err1 := qm.Select(qm.IsFirstLogin, qm.LoginTime).Where(qm.ID.Eq(openIDUser.ID)).Updates(openIDUser)
		if err1 != nil {
			logc.Errorf(l.ctx, "更新SysUser用户失败,%+v", err)
			err = errorx.DB_OPERATE_U_ERROR
			return
		}
	}
	//

	//生成token
	accessSecret := l.svcCtx.Config.JwtAuth.AccessSecret
	accessExpire := l.svcCtx.Config.JwtAuth.AccessExpire
	issuser := l.svcCtx.Config.JwtAuth.Issuer
	//slog.Info("", "accessSecret", accessSecret, "accessExpire", accessExpire)

	//设置token中用户信息
	userJwtInfo := &jwtTool.UserJwtInfo{}

	userJwtInfo.ID = openIDUser.ID
	userJwtInfo.SysType = openIDUser.SysType
	userJwtInfo.Status = openIDUser.Status
	userJwtInfo.RoleID = openIDUser.RoleID
	userJwtInfo.TenantID = openIDUser.TenantID
	if openIDUser.SysUserInfo != nil {
		userJwtInfo.Nickname = openIDUser.SysUserInfo.Nickname
		userJwtInfo.Avatar = openIDUser.SysUserInfo.Avatar
	}

	nowDuration := time.Now().Unix()
	token, err := jwtTool.GetJwtToken(accessSecret, issuser, nowDuration, accessExpire, userJwtInfo)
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
