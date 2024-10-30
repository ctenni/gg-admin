package svc

import (
	"gg-admin/api/admin/internal/config"
	"gg-admin/api/admin/internal/middleware"
	"gg-admin/common/errorx"
	"gg-admin/rpc/sys/client/sysuserservice"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config         config.Config
	CustomRedis    *CustomRedis
	CheckRBAC      rest.Middleware
	CheckJwtBlack  rest.Middleware
	UserTenant     rest.Middleware
	CheckUrl       rest.Middleware
	OperationLog   rest.Middleware
	SysUserService sysuserservice.SysUserService
}

func NewServiceContext(c config.Config) *ServiceContext {
	newRedis := initRedisCache(c)
	sysUserClient := zrpc.MustNewClient(c.SysRpc)

	return &ServiceContext{
		Config:         c,
		CustomRedis:    newRedis,
		CheckRBAC:      middleware.NewCheckRBACMiddleware().Handle,
		CheckJwtBlack:  middleware.NewCheckJwtBlackMiddleware().Handle,
		UserTenant:     middleware.NewUserTenantMiddleware(c).Handle,
		CheckUrl:       middleware.NewCheckUrlMiddleware().Handle,
		OperationLog:   middleware.NewOperationLogMiddleware().Handle,
		SysUserService: sysuserservice.NewSysUserService(sysUserClient),
	}
}

type CustomRedis struct {
	*redis.Redis
	KeyExpire int
}

func initRedisCache(c config.Config) (rc *CustomRedis) {
	rc = &CustomRedis{}
	newRedis := redis.MustNewRedis(c.CustomRedis.RedisConf)

	if !newRedis.Ping() {
		logx.Must(errorx.REDIS_LINK_DATA_ERROR)
		return nil
	}
	rc.Redis = newRedis
	rc.KeyExpire = c.CustomRedis.KeyExpire
	return
}
