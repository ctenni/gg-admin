package user

import (
	"context"
	"gg-admin/common/result"
	"google.golang.org/grpc/metadata"
	"net/http"
	"strconv"

	"gg-admin/api/admin/internal/logic/sys/user"
	"gg-admin/api/admin/internal/svc"
	"gg-admin/api/admin/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 注册
func RegisterHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		//TODO 测试上下文中写入tenantID，gen的query是否有效
		ctx := context.WithValue(r.Context(), "tenantID", 6)
		ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs("tenantID", strconv.FormatInt(6, 10)))
		r = r.WithContext(ctx)

		var req types.RegisterReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := user.NewRegisterLogic(r.Context(), svcCtx)
		resp, err := l.Register(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			responseSuccessBean := result.Success(resp)
			httpx.OkJsonCtx(r.Context(), w, responseSuccessBean)
		}
	}
}
