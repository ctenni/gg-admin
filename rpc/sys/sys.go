package main

import (
	"flag"
	"gg-admin/common/interceptor/rpcserver"
	"gg-admin/common/tool/osTool"
	"github.com/zeromicro/go-zero/core/logx"

	"gg-admin/rpc/sys/internal/config"
	sysrolebtnserviceServer "gg-admin/rpc/sys/internal/server/sysrolebtnservice"
	sysrolemenuserviceServer "gg-admin/rpc/sys/internal/server/sysrolemenuservice"
	sysroleserviceServer "gg-admin/rpc/sys/internal/server/sysroleservice"
	sysuserserviceServer "gg-admin/rpc/sys/internal/server/sysuserservice"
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
	osTool.GetPwdAbsolutePath()
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	ctx := svc.NewServiceContext(c)

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		sysclient.RegisterSysUserServiceServer(grpcServer, sysuserserviceServer.NewSysUserServiceServer(ctx))
		sysclient.RegisterSysRoleServiceServer(grpcServer, sysroleserviceServer.NewSysRoleServiceServer(ctx))
		sysclient.RegisterSysRoleBtnServiceServer(grpcServer, sysrolebtnserviceServer.NewSysRoleBtnServiceServer(ctx))
		sysclient.RegisterSysRoleMenuServiceServer(grpcServer, sysrolemenuserviceServer.NewSysRoleMenuServiceServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	defer s.Stop()

	s.AddUnaryInterceptors(rpcserver.LoggerInterceptor)
	s.AddUnaryInterceptors(rpcserver.ContextInterceptor)

	logx.Infof("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}
