package user

import (
	"gg-admin/common/result"
	"net/http"

	"gg-admin/api/admin/internal/logic/sys/user"
	"gg-admin/api/admin/internal/svc"
	"gg-admin/api/admin/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// xcx login
func LoginXcxHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.LoginXcxReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := user.NewLoginXcxLogic(r.Context(), svcCtx)
		resp, err := l.LoginXcx(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			responseSuccessBean := result.Success(resp)
			httpx.OkJsonCtx(r.Context(), w, responseSuccessBean)
		}
	}
}
