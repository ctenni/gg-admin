package apiMiddleware

import (
	"bytes"
	"context"
	"encoding/json"
	"gg-admin/common/errorx"
	"github.com/zeromicro/go-zero/core/logc"
	"github.com/zeromicro/go-zero/rest/httpx"
	"google.golang.org/grpc/metadata"
	"io"
	"net/http"
	"strconv"
)

type TenantMiddleWare struct {
}

func NewTenantMiddleWare() *TenantMiddleWare {
	return &TenantMiddleWare{}
}

/*
不需认证
不需认证api，从请求中获取tenantId，存入上下文中
*/
func (m *TenantMiddleWare) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		//从r的post请求的请求体中，获取userId值
		tenantIdStruct := struct {
			TenantId int64 `json:"tenantID"`
		}{}
		bodyBytes, _ := io.ReadAll(r.Body)
		logc.Infof(r.Context(), "req: %s", string(bodyBytes))
		r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

		err := json.Unmarshal(bodyBytes, &tenantIdStruct)
		if err != nil {
			logc.Errorf(r.Context(), "从r的post请求的请求体中，获取tenantId值失败 ERR%+v", err)
			err = errorx.TENANT_ID_NOT_EXIST_ERROR
			httpx.ErrorCtx(r.Context(), w, err)
			return
		} else if tenantIdStruct.TenantId <= 0 {
			logc.Errorf(r.Context(), "从r的post请求的请求体中，获取tenantId值为0,TenantId%+v", tenantIdStruct.TenantId)
			err = errorx.TENANT_ID_NOT_EXIST_ERROR
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		ctx := context.WithValue(r.Context(), "tenantID", tenantIdStruct.TenantId)
		ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs("tenantID", strconv.Itoa(int(tenantIdStruct.TenantId))))
		r = r.WithContext(ctx)
		next(w, r)
	}
}
