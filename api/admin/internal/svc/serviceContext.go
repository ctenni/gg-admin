package svc

import (
	"gg-admin/api/admin/internal/config"
	"gg-admin/api/admin/internal/middleware"
	"gg-admin/common/errorx"
	"gg-admin/common/jwtTool"
	"gg-admin/rpc/superAdmin/client/sysapiservice"
	"gg-admin/rpc/superAdmin/client/sysmenuservice"
	"gg-admin/rpc/superAdmin/client/systenantservice"
	"gg-admin/rpc/sys/client/sysrolebtnservice"
	"gg-admin/rpc/sys/client/sysrolemenuservice"
	"gg-admin/rpc/sys/client/sysroleservice"
	"gg-admin/rpc/sys/client/sysuserservice"
	"gg-admin/rpc/userAuth/client/userauthservice"
	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config      config.Config
	CustomRedis *CustomRedis
	UserJwtInfo *jwtTool.UserJwtInfo
	CasbinRBAC  *casbin.Enforcer

	CheckRBAC     rest.Middleware
	CheckJwtBlack rest.Middleware
	UserTenant    rest.Middleware
	OperationLog  rest.Middleware

	//超管独用
	SysTenantService systenantservice.SysTenantService
	SysMenuService   sysmenuservice.SysMenuService
	SysApiService    sysapiservice.SysApiService

	//系统独用
	UserAuthService    userauthservice.UserAuthService
	SysUserService     sysuserservice.SysUserService
	SysRoleService     sysroleservice.SysRoleService
	SysRoleBtnService  sysrolebtnservice.SysRoleBtnService
	SysRoleMenuService sysrolemenuservice.SysRoleMenuService
}

func NewServiceContext(c config.Config) *ServiceContext {
	newRedis := initRedisCache(c)
	//超管独用
	superAdminRpcClient := zrpc.MustNewClient(c.SuperAdminRpc)

	userAuthClient := zrpc.MustNewClient(c.UserAuthRpc)
	sysUserClient := zrpc.MustNewClient(c.SysRpc)

	return &ServiceContext{
		Config:        c,
		CustomRedis:   newRedis,
		CasbinRBAC:    initCasbinRBAC(c),
		UserJwtInfo:   &jwtTool.UserJwtInfo{},
		CheckRBAC:     middleware.NewCheckRBACMiddleware().Handle,
		CheckJwtBlack: middleware.NewCheckJwtBlackMiddleware(newRedis.Redis).Handle,
		UserTenant:    middleware.NewUserTenantMiddleware(c).Handle,
		OperationLog:  middleware.NewOperationLogMiddleware().Handle,

		//超管独用
		SysTenantService: systenantservice.NewSysTenantService(superAdminRpcClient),
		SysMenuService:   sysmenuservice.NewSysMenuService(superAdminRpcClient),
		SysApiService:    sysapiservice.NewSysApiService(superAdminRpcClient),

		UserAuthService:    userauthservice.NewUserAuthService(userAuthClient),
		SysUserService:     sysuserservice.NewSysUserService(sysUserClient),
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

func initCasbinRBAC(c config.Config) (e *casbin.Enforcer) {
	dsn := c.Mysql.DS
	adapter, err := gormadapter.NewAdapter("mysql", dsn, true)
	if err != nil {
		logx.Errorf("CasbinRBAC gormadapter NewAdapter err: %v", err)
	}

	m := model.NewModel()
	m.AddDef("r", "r", "sub, dom, obj, act")
	m.AddDef("p", "p", "sub, dom, obj, act")
	m.AddDef("g", "g", "_, _, _")
	//有1个deny则false
	m.AddDef("e", "e", "some(where (p.eft == allow))")
	m.AddDef("m", "m", "g(r.sub, p.sub, r.dom) && r.dom == p.dom && r.obj == p.obj && r.act == p.act")

	e, err = casbin.NewEnforcer(m, adapter)
	if err != nil {
		logx.Errorf("CasbinRBAC Init err:%v", err)
	}

	return
}
