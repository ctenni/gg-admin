package ns

import (
	"context"
	"fmt"
	"gg-admin/api/admin/internal/svc"
	"gg-admin/api/admin/internal/types"
	"gg-admin/common/jwtTool"
	"gg-admin/rpc/k8sApi/pb/k8sApiClient"
	"github.com/jinzhu/copier"
	"github.com/zeromicro/go-zero/core/logc"

	"encoding/json"
	"github.com/zeromicro/go-zero/core/logx"
)

type GetPodsByNsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// GetPodsByNs
func NewGetPodsByNsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetPodsByNsLogic {
	userJwtInfoStr := ctx.Value("userJwtInfo")
	userJwtInfo := &jwtTool.UserJwtInfo{}
	err := json.Unmarshal([]byte(fmt.Sprintf("%s", userJwtInfoStr)), userJwtInfo)
	if err != nil {
		logc.Error(ctx, "从请求体的上下文中获取 userJwtInfo 失败 ", err.Error())
	} else {
		svcCtx.UserJwtInfo = userJwtInfo
	}

	return &GetPodsByNsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetPodsByNsLogic) GetPodsByNs(req *types.GetPodsByNsReq) (resp *types.GetPodsByNsResp, err error) {
	resp = &types.GetPodsByNsResp{}
	gReq := &k8sApiClient.GetPodsByNsReq{}
	copier.Copy(gReq, req)
	gResp, err := l.svcCtx.K8sApiService.GetPodsByNs(l.ctx, gReq)
	if err != nil {
		l.Logger.Errorf("GetPodsByNsLogic GetPodsByNs,req:%+v ERR:%v", req, err)
		return
	}
	copier.Copy(resp, gResp)
	return
}
