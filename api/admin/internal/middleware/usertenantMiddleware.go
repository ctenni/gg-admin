package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"gg-admin/api/admin/internal/config"
	"gg-admin/common/errorx"
	"gg-admin/common/jwtTool"
	"gg-admin/rpc/sys/client/sysusertenantservice"
	"gg-admin/rpc/sys/pb/sysclient"
	"github.com/zeromicro/go-zero/core/discov"
	"github.com/zeromicro/go-zero/core/logc"
	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc/metadata"
	"net/http"
	"strconv"
)

type UserTenantMiddleware struct {
	SysUserTenantService sysusertenantservice.SysUserTenantService
}

func NewUserTenantMiddleware(c config.Config) *UserTenantMiddleware {
	return &UserTenantMiddleware{
		SysUserTenantService: sysusertenantservice.NewSysUserTenantService(zrpc.MustNewClient(zrpc.RpcClientConf{
			Etcd: discov.EtcdConf{
				Hosts: c.SysRpc.Etcd.Hosts,
				Key:   c.SysRpc.Etcd.Key,
			},
		})),
	}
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

		userJwtInfoStr := r.Context().Value("userJwtInfo")
		userJwtInfo := &jwtTool.UserJwtInfo{}
		err := json.Unmarshal([]byte(fmt.Sprintf("%s", userJwtInfoStr)), userJwtInfo)
		if err != nil || userJwtInfo.ID <= 0 {
			logc.Errorf(r.Context(), "【ERR-API-GATEWAY】从请求体的上下文中获取 userJwtInfo 失败 ERR:%+V", err)
			err = errorx.URMP_TOKEN_USERID_NO_EXIST_ERROR
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		logc.Infof(r.Context(), "【INFO-API-GATEWAY】从r上下文中获取，userJwtInfo；%+v", userJwtInfo)
		//获取当前用户关联的租户信息
		gReq := &sysclient.SysUserTenantGetByUserIDReq{
			UserID: 1,
		}
		gResp, err := m.SysUserTenantService.GetByUserID(context.Background(), gReq)
		logc.Infof(r.Context(), "【INFO-API-GATEWAY】用户关联学校信息，gResp；%+v", gResp)
		logc.Info(r.Context(), "【INFO-API-GATEWAY】用户关联学校信息，gResp；%+v", gResp)
		if err != nil {
			logc.Errorf(r.Context(), "【ERR-API-GATEWAY】从UserClient中获取用户上一次关联的学校信息失败,err:%+v", err)
			err = errorx.SERVER_SERVICE_RPC__ERROR
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		if gResp.SysUserTenant.TenantID <= 0 {
			logc.Errorf(r.Context(), "【ERR-API-GATEWAY】从UserClient中获取用户上一次关联的学校信息失败,%+v", gResp.SysUserTenant)
			err = errorx.USER_TENANT_NOT_EXIST_ERROR
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		ctx := context.WithValue(r.Context(), "tenantID", 1)
		ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs("tenantID", strconv.FormatInt(1, 10)))
		r = r.WithContext(ctx)
		next(w, r)

	}
}
