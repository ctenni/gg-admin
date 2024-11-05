package main

import (
	"flag"
	"fmt"
	"gg-admin/common/interceptor/rpcserver"

	"gg-admin/rpc/sys/internal/config"
	sysmenuserviceServer "gg-admin/rpc/sys/internal/server/sysmenuservice"
	sysrolebtnserviceServer "gg-admin/rpc/sys/internal/server/sysrolebtnservice"
	sysrolemenuserviceServer "gg-admin/rpc/sys/internal/server/sysrolemenuservice"
	sysroleserviceServer "gg-admin/rpc/sys/internal/server/sysroleservice"
	systenantserviceServer "gg-admin/rpc/sys/internal/server/systenantservice"
	sysuserserviceServer "gg-admin/rpc/sys/internal/server/sysuserservice"
	sysusertenantserviceServer "gg-admin/rpc/sys/internal/server/sysusertenantservice"
	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/pb/sysclient"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/sys.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	ctx := svc.NewServiceContext(c)

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		sysclient.RegisterSysTenantServiceServer(grpcServer, systenantserviceServer.NewSysTenantServiceServer(ctx))
		sysclient.RegisterSysUserServiceServer(grpcServer, sysuserserviceServer.NewSysUserServiceServer(ctx))
		sysclient.RegisterSysUserTenantServiceServer(grpcServer, sysusertenantserviceServer.NewSysUserTenantServiceServer(ctx))
		sysclient.RegisterSysMenuServiceServer(grpcServer, sysmenuserviceServer.NewSysMenuServiceServer(ctx))
		sysclient.RegisterSysRoleServiceServer(grpcServer, sysroleserviceServer.NewSysRoleServiceServer(ctx))
		sysclient.RegisterSysRoleBtnServiceServer(grpcServer, sysrolebtnserviceServer.NewSysRoleBtnServiceServer(ctx))
		sysclient.RegisterSysRoleMenuServiceServer(grpcServer, sysrolemenuserviceServer.NewSysRoleMenuServiceServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	defer s.Stop()

	s.AddUnaryInterceptors(rpcserver.LoggerInterceptor)
	//s.AddUnaryInterceptors(rpcserver.ContextInterceptor)
	
	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}
