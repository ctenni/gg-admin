package main

import (
	"context"
	"flag"
	"gg-admin/api/admin/internal/config"
	"gg-admin/api/admin/internal/handler"
	"gg-admin/api/admin/internal/svc"
	"gg-admin/common/errorx"
	"gg-admin/common/tool/osTool"
	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
	"google.golang.org/grpc/status"
	"net/http"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/admin-api.yaml", "the config file")

func main() {
	osTool.GetPwdAbsolutePath()
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	ctx := svc.NewServiceContext(c)

	handler.RegisterHandlers(server, ctx)

	//添加全局中间件,请求会按照 server.Use() 顺序执行
	//全局操作日志
	server.Use(ctx.OperationLog)
	//jwt黑名单校验
	//server.Use(ctx.CheckJwtBlack)
	//权限校验
	server.Use(ctx.CheckRBAC)

	httpx.SetErrorHandlerCtx(func(ctx context.Context, err error) (httpCodeResp int, errResp any) {
		errx := errorx.SERVER_COMMON_ERROR
		causeErr := errors.Cause(err)
		if e, ok := causeErr.(*errorx.CustomError); ok {
			// 自定义err
			errx.Code = e.Code
			errx.Msg = e.Msg
		} else if e, ok := status.FromError(err); ok {
			// grpc err
			errx.Code = int(e.Code())
			errx.Msg = e.Message()
		} else {
			//errx.Code = http.StatusInternalServerError
			errx.Msg = causeErr.Error()
		}

		httpCodeResp = http.StatusOK
		errResp = errx.ErrResp()
		return
	})

	logx.Infof("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
