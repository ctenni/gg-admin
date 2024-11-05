package svc

import (
	"gg-admin/api/admin/internal/config"
	"gg-admin/api/admin/internal/middleware"
	"gg-admin/common/errorx"
	"gg-admin/common/jwtTool"
	"gg-admin/rpc/sys/client/sysmenuservice"
	"gg-admin/rpc/sys/client/sysrolebtnservice"
	"gg-admin/rpc/sys/client/sysrolemenuservice"
	"gg-admin/rpc/sys/client/sysroleservice"
	"gg-admin/rpc/sys/client/systenantservice"
	"gg-admin/rpc/sys/client/sysuserservice"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config             config.Config
	CustomRedis        *CustomRedis
	UserJwtInfo        *jwtTool.UserJwtInfo
	CheckRBAC          rest.Middleware
	CheckJwtBlack      rest.Middleware
	UserTenant         rest.Middleware
	OperationLog       rest.Middleware
	SysTenantService   systenantservice.SysTenantService
	SysUserService     sysuserservice.SysUserService
	SysMenuService     sysmenuservice.SysMenuService
	SysRoleService     sysroleservice.SysRoleService
	SysRoleBtnService  sysrolebtnservice.SysRoleBtnService
	SysRoleMenuService sysrolemenuservice.SysRoleMenuService
}

func NewServiceContext(c config.Config) *ServiceContext {
	newRedis := initRedisCache(c)
	sysUserClient := zrpc.MustNewClient(c.SysRpc)

	return &ServiceContext{
		Config:             c,
		CustomRedis:        newRedis,
		UserJwtInfo:        &jwtTool.UserJwtInfo{},
		CheckRBAC:          middleware.NewCheckRBACMiddleware().Handle,
		CheckJwtBlack:      middleware.NewCheckJwtBlackMiddleware(newRedis.Redis).Handle,
		UserTenant:         middleware.NewUserTenantMiddleware(c).Handle,
		OperationLog:       middleware.NewOperationLogMiddleware().Handle,
		SysTenantService:   systenantservice.NewSysTenantService(sysUserClient),
		SysUserService:     sysuserservice.NewSysUserService(sysUserClient),
		SysMenuService:     sysmenuservice.NewSysMenuService(sysUserClient),
		SysRoleService:     sysroleservice.NewSysRoleService(sysUserClient),
		SysRoleBtnService:  sysrolebtnservice.NewSysRoleBtnService(sysUserClient),
		SysRoleMenuService: sysrolemenuservice.NewSysRoleMenuService(sysUserClient),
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
