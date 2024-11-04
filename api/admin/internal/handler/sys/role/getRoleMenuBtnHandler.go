package role

import (
	"gg-admin/api/admin/internal/logic/sys/role"
	"gg-admin/api/admin/internal/svc"
	"gg-admin/api/admin/internal/types"
	"gg-admin/common/result"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

// 获取角色菜单按钮权限
func GetRoleMenuBtnHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetRoleMenuBtnReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := role.NewGetRoleMenuBtnLogic(r.Context(), svcCtx)
		resp, err := l.GetRoleMenuBtn(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			responseSuccessBean := result.Success(resp)
			httpx.OkJsonCtx(r.Context(), w, responseSuccessBean)
		}
	}
}
