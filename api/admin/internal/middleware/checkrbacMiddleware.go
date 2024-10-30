package middleware

import (
	"github.com/zeromicro/go-zero/core/logx"
	"net/http"
	"strings"
)

type CheckRBACMiddleware struct {
}

func NewCheckRBACMiddleware() *CheckRBACMiddleware {
	return &CheckRBACMiddleware{}
}

func (m *CheckRBACMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO generate middleware implement function, delete after code implementation
		uri := strings.Split(r.RequestURI, "?")[0]

		//跳过校验权限的uri
		//登录、注册、登出、获取验证码等
		nestUris := []string{
			"/admin-api/sys/user/captcha",
			"/admin-api/sys/user/register",
			"/admin-api/sys/user/login",
			"/admin-api/sys/user/loginXcx",
			"/admin-api/sys/user/info",
			"/admin-api/sys/user/logout",
		}
		for _, nestUri := range nestUris {
			if uri == nestUri {
				logx.Debugf("uri:%s 跳过权限校验", uri)
				next(w, r)
				return
			}
		}
		if uri == "/api/sys/user//info" {
			next(w, r)
			return
		}

		// Passthrough to next handler if need
		next(w, r)
	}
}
