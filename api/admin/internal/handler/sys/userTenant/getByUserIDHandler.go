package userTenant

import (
	"gg-admin/common/result"
	"net/http"

	"gg-admin/api/admin/internal/logic/sys/userTenant"
	"gg-admin/api/admin/internal/svc"
	"gg-admin/api/admin/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 通过userID获取用户租户关联
func GetByUserIDHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.SysUserTenantGetByUserIDReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := userTenant.NewGetByUserIDLogic(r.Context(), svcCtx)
		resp, err := l.GetByUserID(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			responseSuccessBean := result.Success(resp)
			httpx.OkJsonCtx(r.Context(), w, responseSuccessBean)
		}
	}
}
