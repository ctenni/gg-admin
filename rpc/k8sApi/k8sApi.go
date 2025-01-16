package main

import (
	"flag"
	"fmt"
	"gg-admin/common/interceptor/rpcserver"

	"gg-admin/rpc/k8sApi/internal/config"
	k8sapiserviceServer "gg-admin/rpc/k8sApi/internal/server/k8sapiservice"
	"gg-admin/rpc/k8sApi/internal/svc"
	"gg-admin/rpc/k8sApi/pb/k8sApiClient"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/k8sApi.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	ctx := svc.NewServiceContext(c)

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		k8sApiClient.RegisterK8SApiServiceServer(grpcServer, k8sapiserviceServer.NewK8sApiServiceServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	defer s.Stop()

	s.AddUnaryInterceptors(rpcserver.LoggerInterceptor)

	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}
