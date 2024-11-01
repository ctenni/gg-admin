package roleBtns

import (
	"gg-admin/api/admin/internal/logic/sys/roleBtns"
	"gg-admin/api/admin/internal/svc"
	"gg-admin/api/admin/internal/types"
	"gg-admin/common/result"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

// 设置角色按钮关联
func SetRoleBtnHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.SysRoleBtnsSetRoleBtnReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := roleBtns.NewSetRoleBtnLogic(r.Context(), svcCtx)
		resp, err := l.SetRoleBtn(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			responseSuccessBean := result.Success(resp)
			httpx.OkJsonCtx(r.Context(), w, responseSuccessBean)
		}
	}
}
