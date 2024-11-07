package menu

import (
	"gg-admin/api/admin/internal/logic/superAdmin/menu"
	"gg-admin/api/admin/internal/svc"
	"gg-admin/api/admin/internal/types"
	"gg-admin/common/result"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

// 获取菜单列表
func ListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.SysMenuListReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := menu.NewListLogic(r.Context(), svcCtx)
		resp, err := l.List(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			responseSuccessBean := result.Success(resp)
			httpx.OkJsonCtx(r.Context(), w, responseSuccessBean)
		}
	}
}
