package main

import (
	"flag"
	"gg-admin/common/interceptor/rpcserver"
	"gg-admin/common/tool/osTool"
	"github.com/zeromicro/go-zero/core/logx"

	"gg-admin/rpc/superAdmin/internal/config"
	sysapiserviceServer "gg-admin/rpc/superAdmin/internal/server/sysapiservice"
	sysmenuserviceServer "gg-admin/rpc/superAdmin/internal/server/sysmenuservice"
	systenantserviceServer "gg-admin/rpc/superAdmin/internal/server/systenantservice"
	"gg-admin/rpc/superAdmin/internal/svc"
	"gg-admin/rpc/superAdmin/pb/superAdminclient"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/superAdmin.yaml", "the config file")

func main() {
	osTool.GetPwdAbsolutePath()
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	ctx := svc.NewServiceContext(c)

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		superAdminclient.RegisterSysTenantServiceServer(grpcServer, systenantserviceServer.NewSysTenantServiceServer(ctx))
		superAdminclient.RegisterSysMenuServiceServer(grpcServer, sysmenuserviceServer.NewSysMenuServiceServer(ctx))
		superAdminclient.RegisterSysApiServiceServer(grpcServer, sysapiserviceServer.NewSysApiServiceServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	defer s.Stop()

	s.AddUnaryInterceptors(rpcserver.LoggerInterceptor)
	//s.AddUnaryInterceptors(rpcserver.ContextInterceptor)

	logx.Infof("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}
