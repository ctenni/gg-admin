package api

import (
	"context"
	"fmt"
	"gg-admin/common/jwtTool"
	"gg-admin/rpc/superAdmin/pb/superAdminclient"
	"github.com/jinzhu/copier"
	"github.com/zeromicro/go-zero/core/logc"

	"gg-admin/api/admin/internal/svc"
	"gg-admin/api/admin/internal/types"

	"encoding/json"
	"github.com/zeromicro/go-zero/core/logx"
)

type ListParentLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// api父级列表获取
func NewListParentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListParentLogic {
	userJwtInfoStr := ctx.Value("userJwtInfo")
	userJwtInfo := &jwtTool.UserJwtInfo{}
	err := json.Unmarshal([]byte(fmt.Sprintf("%s", userJwtInfoStr)), userJwtInfo)
	if err != nil {
		logc.Error(ctx, "从请求体的上下文中获取 userJwtInfo 失败 ", err.Error())
	} else {
		svcCtx.UserJwtInfo = userJwtInfo
	}

	return &ListParentLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListParentLogic) ListParent(req *types.SysApiListParentReq) (resp *types.SysApiListParentResp, err error) {
	resp = &types.SysApiListParentResp{}
	gReq := &superAdminclient.SysApiListParentReq{}
	copier.Copy(gReq, req)
	gResp, err := l.svcCtx.SysApiService.ListParent(l.ctx, gReq)
	if err != nil {
		l.Logger.Errorf("ListParentLogic ListParent,req:%+v ERR:%v", req, err)
		return
	}
	copier.Copy(resp, gResp)
	return
}
