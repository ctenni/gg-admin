package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"gg-admin/common/jwtTool"
	"gg-admin/rpc/authHub/client/casbinruleservice"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/zrpc"
	"net/http"
	"strings"
)

type CheckRBACMiddleware struct {
	CasbinRuleService casbinruleservice.CasbinRuleService
}

func NewCheckRBACMiddleware(authHubClient zrpc.Client) *CheckRBACMiddleware {
	return &CheckRBACMiddleware{
		CasbinRuleService: casbinruleservice.NewCasbinRuleService(authHubClient),
	}
}

func (m *CheckRBACMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uri := strings.Split(r.RequestURI, "?")[0]
		method := strings.ToUpper(r.Method)

		token := r.Header.Get("Authorization")
		logx.Debugf("token:%v", token)
		userJwtInfoStr := r.Context().Value("userJwtInfo")
		userJwtInfo := &jwtTool.UserJwtInfo{}
		err := json.Unmarshal([]byte(fmt.Sprintf("%s", userJwtInfoStr)), userJwtInfo)
		if err != nil {
			logx.Error(r.Context(), "从请求体的上下文中获取 userJwtInfo 失败 ", err.Error())
		} else {
			logx.Debugf("从请求体的上下文中获取 userJwtInfo 成功 %+v", userJwtInfo)
		}

		//跳过校验权限的uri
		//登录、注册、登出、获取验证码等
		ignoreUris := []string{

			"/admin-api/authHub/user/captcha",
			"/admin-api/authHub/user/register",
			"/admin-api/authHub/user/login",
			"/admin-api/authHub/user/loginXcx",

			"/admin-api/sys/user/getInfo",
			"/admin-api/sys/user/getMenu",
			"/admin-api/sys/user/changePassword",

			"/admin-api/sys/user/logout",
		}
		for _, nestUri := range ignoreUris {
			if uri == nestUri {
				logx.Debugf("uri:%s 跳过权限校验", uri)
				next(w, r)
				return
			}
		}

		gResp, err := m.CasbinRuleService.CheckRbac(context.Background(), &casbinruleservice.CheckRbacReq{
			TenantID: userJwtInfo.TenantID,
			RoleID:   userJwtInfo.RoleID,
			UserID:   userJwtInfo.ID,
			Path:     uri,
			Method:   method,
		})
		if err != nil {
			logx.Error(r.Context(), "casbin规则校验失败 ", err.Error())
			w.WriteHeader(http.StatusForbidden)
			//httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		if !gResp.Ok {
			logx.Debugf("CheckRBACMiddleware 用户有访问该资源的权限,UserJwtInfo:%v uri:%v method:%v", userJwtInfo, uri, method)
			logx.Error(r.Context(), "用户没有访问该资源的权限")
			w.WriteHeader(http.StatusForbidden)
			//httpx.ErrorCtx(r.Context(), w, err)
			return
		} else {
			logx.Debugf("CheckRBACMiddleware 用户有访问该资源的权限,UserJwtInfo:%v uri:%v method:%v", userJwtInfo, uri, method)
			// Passthrough to next handler if need
			next(w, r)
		}

	}
}
