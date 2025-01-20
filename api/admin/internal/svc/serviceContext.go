package svc

import (
	"gg-admin/api/admin/internal/config"
	"gg-admin/api/admin/internal/middleware"
	"gg-admin/common/errorx"
	"gg-admin/common/jwtTool"
	"gg-admin/rpc/authHub/client/authhubservice"
	"gg-admin/rpc/authHub/client/casbinruleservice"
	"gg-admin/rpc/k8sApi/client/k8sapiservice"
	"gg-admin/rpc/superAdmin/client/sysapiservice"
	"gg-admin/rpc/superAdmin/client/sysmenuservice"
	"gg-admin/rpc/superAdmin/client/systenantservice"
	"gg-admin/rpc/sys/client/sysoperatelogservice"
	"gg-admin/rpc/sys/client/sysrolebtnservice"
	"gg-admin/rpc/sys/client/sysrolemenuservice"
	"gg-admin/rpc/sys/client/sysroleservice"
	"gg-admin/rpc/sys/client/sysuserservice"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config      config.Config
	CustomRedis *CustomRedis
	UserJwtInfo *jwtTool.UserJwtInfo

	CheckRBAC     rest.Middleware
	CheckJwtBlack rest.Middleware
	UserTenant    rest.Middleware
	OperationLog  rest.Middleware

	//超管独用
	SysTenantService systenantservice.SysTenantService
	SysMenuService   sysmenuservice.SysMenuService
	SysApiService    sysapiservice.SysApiService

	//认证授权中心
	AuthHubService    authhubservice.AuthHubService
	CasbinRuleService casbinruleservice.CasbinRuleService
	//系统
	SysUserService       sysuserservice.SysUserService
	SysRoleService       sysroleservice.SysRoleService
	SysRoleBtnService    sysrolebtnservice.SysRoleBtnService
	SysRoleMenuService   sysrolemenuservice.SysRoleMenuService
	SysOperateLogService sysoperatelogservice.SysOperateLogService
	//k8sApi
	K8sApiService k8sapiservice.K8sApiService
}

func NewServiceContext(c config.Config) *ServiceContext {
	newRedis := initRedisCache(c)
	//超管独用
	superAdminRpcClient := zrpc.MustNewClient(c.SuperAdminRpc)

	authHubClient := zrpc.MustNewClient(c.UserAuthRpc)
	sysClient := zrpc.MustNewClient(c.SysRpc)

	//k8sapi
	//k8sApiClient := zrpc.MustNewClient(c.K8sApiRpc)

	return &ServiceContext{
		Config:        c,
		CustomRedis:   newRedis,
		UserJwtInfo:   &jwtTool.UserJwtInfo{},
		CheckRBAC:     middleware.NewCheckRBACMiddleware(authHubClient).Handle,
		CheckJwtBlack: middleware.NewCheckJwtBlackMiddleware(c, newRedis.Redis).Handle,
		UserTenant:    middleware.NewUserTenantMiddleware(c).Handle,
		OperationLog:  middleware.NewOperationLogMiddleware(sysClient).Handle,

		SysTenantService: systenantservice.NewSysTenantService(superAdminRpcClient),
		SysMenuService:   sysmenuservice.NewSysMenuService(superAdminRpcClient),
		SysApiService:    sysapiservice.NewSysApiService(superAdminRpcClient),

		AuthHubService:    authhubservice.NewAuthHubService(authHubClient),
		CasbinRuleService: casbinruleservice.NewCasbinRuleService(authHubClient),

		SysUserService:       sysuserservice.NewSysUserService(sysClient),
		SysRoleService:       sysroleservice.NewSysRoleService(sysClient),
		SysRoleBtnService:    sysrolebtnservice.NewSysRoleBtnService(sysClient),
		SysRoleMenuService:   sysrolemenuservice.NewSysRoleMenuService(sysClient),
		SysOperateLogService: sysoperatelogservice.NewSysOperateLogService(sysClient),

		//k8sApi
		//K8sApiService: k8sapiservice.NewK8sApiService(k8sApiClient),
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
