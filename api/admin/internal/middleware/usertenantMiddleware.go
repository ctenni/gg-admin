package middleware

import (
	"context"
	"gg-admin/api/admin/internal/config"
	"google.golang.org/grpc/metadata"
	"net/http"
	"strconv"
)

type UserTenantMiddleware struct {
}

func NewUserTenantMiddleware(c config.Config) *UserTenantMiddleware {
	return &UserTenantMiddleware{}
}

/*
需认证
需认证api，从请求中获取userId，调用UserClient获取用户上一次关联的学校信息，将tenantID存入上下文中
*/

func (m *UserTenantMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		//根据请求中的userId,调用UserClient获取用户上一次关联的学校信息，将tenantId存入上下文中
		//从r的post请求的请求体中，获取userId值

		//从请求体的上下文中获取
		//userId, err := strconv.ParseInt(fmt.Sprintf("%s", r.Context().Value("userId")), 10, 64)

		ctx := context.WithValue(r.Context(), "tenantID", 1)
		ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs("tenantID", strconv.FormatInt(1, 10)))
		r = r.WithContext(ctx)
		next(w, r)

	}
}
