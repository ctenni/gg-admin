package rpcserver

import (
	"context"
	"fmt"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"strconv"
)

/*
在服务器端实现一个 gRPC 拦截器，这个拦截器会在 gRPC 方法调用之前执行，并确保从传入的 Context 中提取 tenantID 并将其传递给后续的处理器
*/
func ContextInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	// 从 Context 中提取 tenantID
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, status.Errorf(codes.Internal, "【ERR-GRPC-ContextInterceptor】无法从context中提取元数据")
	}
	if md["tenantid"] == nil || len(md["tenantid"]) == 0 || len(fmt.Sprintf("%s", md["tenantid"][0])) <= 0 {
		logx.Error("【ERR-GRPC-ContextInterceptor】租户信息为空")
		return nil, status.Errorf(codes.InvalidArgument, "租户信息不存在")
	} else {
		tenantID, err := strconv.Atoi(md["tenantid"][0])
		logx.Info("【GRPC-ContextInterceptor】获取到的 tenantID 为:", tenantID)
		if err != nil || tenantID <= 0 {
			logx.Error("【ERR-GRPC-ContextInterceptor】租户信息格式错误")
			return nil, status.Errorf(codes.InvalidArgument, "租户信息格式错误")
		}
		// 创建一个新的 Context，将 tenantID 添加到其中
		ctx = context.WithValue(ctx, "tenantID", tenantID)
		// 调用处理器，并将新的 Context 传递给它
		return handler(ctx, req)
	}
}
