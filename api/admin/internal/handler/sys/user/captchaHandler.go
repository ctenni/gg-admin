package user

import (
	"gg-admin/common/result"
	"net/http"

	"gg-admin/api/admin/internal/logic/sys/user"
	"gg-admin/api/admin/internal/svc"
	"gg-admin/api/admin/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 验证码
func CaptchaHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.CaptchaReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := user.NewCaptchaLogic(r.Context(), svcCtx)
		resp, err := l.Captcha(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			responseSuccessBean := result.Success(resp)
			httpx.OkJsonCtx(r.Context(), w, responseSuccessBean)
		}
	}
}
