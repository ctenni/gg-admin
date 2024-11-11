package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"gg-admin/common/jwtTool"
	"gg-admin/common/tool/httpTool"
	"gg-admin/rpc/sys/client/sysoperatelogservice"
	"gg-admin/rpc/sys/pb/sysclient"
	"github.com/ua-parser/uap-go/uaparser"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc/metadata"
	"io"
	"net/http"
	"strconv"
	"time"
)

type OperationLogMiddleware struct {
	SysOperateLogService sysoperatelogservice.SysOperateLogService
}

func NewOperationLogMiddleware(sysClient zrpc.Client) *OperationLogMiddleware {
	return &OperationLogMiddleware{
		SysOperateLogService: sysoperatelogservice.NewSysOperateLogService(sysClient),
	}
}

func (m *OperationLogMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")
		logx.Debugf("token:%v", token)
		userJwtInfoStr := r.Context().Value("userJwtInfo")
		userJwtInfo := &jwtTool.UserJwtInfo{}
		err := json.Unmarshal([]byte(fmt.Sprintf("%s", userJwtInfoStr)), userJwtInfo)
		if err != nil {
			logx.Error(r.Context(), "从请求体的上下文中获取 userJwtInfo 失败 ", err.Error())
		} else {
			logx.Debugf("从请求体的上下文中获取 userJwtInfo 成功 %+v", userJwtInfo)
		}

		startTime := time.Now()

		bodyBytes, _ := io.ReadAll(r.Body)
		r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

		//自定义http 响应器
		// 创建自定义 ResponseWriter
		crw := &customResponseWriter{ResponseWriter: w, body: make([]byte, 0)}

		// 调用下一个处理函数
		next(crw, r)

		// 获取响应状态码和响应体
		responseBoy := string(crw.body)

		//截取前4000个rune字符串
		if len([]rune(responseBoy)) > 4000 {
			responseBoy = string([]rune(responseBoy)[:4000])
		}

		//responseBoy := string(w)
		// 响应参数较多,可以不打印
		//logx.WithContext(r.Context()).Infof("Response: %s %s %s", r.Method, r.RequestURI, responseBoy)

		userAgent := r.Header.Get("User-Agent")
		parser := uaparser.NewFromSaved()
		ua := parser.Parse(userAgent)

		browser := ua.UserAgent.Family + " " + ua.UserAgent.Major
		os := ua.Os.Family + " " + ua.Os.Major
		// 打印请求和响应耗时
		duration := time.Since(startTime)

		gReq := &sysclient.SysOperateLogCreateReq{
			SysOperateLog: &sysclient.SysOperateLog{
				UserID:   userJwtInfo.ID,
				Nickname: userJwtInfo.Nickname,
				Method:   r.Method,
				Url:      r.RequestURI,
				Req:      string(bodyBytes),
				Resp:     responseBoy,
				UseTime:  duration.Milliseconds(),
				Browser:  browser,
				Os:       os,
				IP:       httpTool.GetRemoteIp(r),
			},
		}
		//ctx := context.WithValue(r.Context(), "tenantID", userJwtInfo.TenantID)
		ctx := metadata.NewOutgoingContext(context.Background(), metadata.Pairs("tenantID", strconv.FormatInt(userJwtInfo.TenantID, 10)))
		gResp, err := m.SysOperateLogService.Create(ctx, gReq)
		if err != nil {
			logx.Error(r.Context(), "创建操作日志失败", err.Error())
		} else {
			logx.Debugf("创建操作日志成功 %+v", gResp)
		}
	}
}

// 自定义 ResponseWriter
type customResponseWriter struct {
	http.ResponseWriter
	statusCode int
	body       []byte
}

func (crw *customResponseWriter) Write(body []byte) (int, error) {
	crw.body = body
	return crw.ResponseWriter.Write(body)
}

// WriteHeader 重写 WriteHeader 方法，捕获状态码
func (r *customResponseWriter) WriteHeader(statusCode int) {
	r.statusCode = statusCode
	r.ResponseWriter.WriteHeader(statusCode)
}
