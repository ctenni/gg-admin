package main

import (
	"flag"
	"gg-admin/common/interceptor/rpcserver"
	"gg-admin/common/tool/osTool"
	"github.com/zeromicro/go-zero/core/logx"

	"gg-admin/rpc/userAuth/internal/config"
	userauthserviceServer "gg-admin/rpc/userAuth/internal/server/userauthservice"
	"gg-admin/rpc/userAuth/internal/svc"
	"gg-admin/rpc/userAuth/pb/userAuthClient"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/userAuth.yaml", "the config file")

func main() {
	osTool.GetPwdAbsolutePath()
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	ctx := svc.NewServiceContext(c)

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		userAuthClient.RegisterUserAuthServiceServer(grpcServer, userauthserviceServer.NewUserAuthServiceServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	defer s.Stop()

	s.AddUnaryInterceptors(rpcserver.LoggerInterceptor)

	logx.Infof("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}
