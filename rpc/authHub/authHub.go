package main

import (
	"flag"
	"fmt"
	"gg-admin/common/interceptor/rpcserver"

	"gg-admin/rpc/authHub/internal/config"
	authhubserviceServer "gg-admin/rpc/authHub/internal/server/authhubservice"
	casbinruleserviceServer "gg-admin/rpc/authHub/internal/server/casbinruleservice"
	"gg-admin/rpc/authHub/internal/svc"
	"gg-admin/rpc/authHub/pb/authHubClient"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/authHub.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	ctx := svc.NewServiceContext(c)

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		authHubClient.RegisterAuthHubServiceServer(grpcServer, authhubserviceServer.NewAuthHubServiceServer(ctx))
		authHubClient.RegisterCasbinRuleServiceServer(grpcServer, casbinruleserviceServer.NewCasbinRuleServiceServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	defer s.Stop()

	s.AddUnaryInterceptors(rpcserver.LoggerInterceptor)

	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}
