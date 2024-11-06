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

type CreateParentLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// api父级创建
func NewCreateParentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateParentLogic {
	userJwtInfoStr := ctx.Value("userJwtInfo")
	userJwtInfo := &jwtTool.UserJwtInfo{}
	err := json.Unmarshal([]byte(fmt.Sprintf("%s", userJwtInfoStr)), userJwtInfo)
	if err != nil {
		logc.Error(ctx, "从请求体的上下文中获取 userJwtInfo 失败 ", err.Error())
	} else {
		svcCtx.UserJwtInfo = userJwtInfo
	}

	return &CreateParentLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateParentLogic) CreateParent(req *types.SysApiCreateParentReq) (resp *types.SysApiCreateParentResp, err error) {
	resp = &types.SysApiCreateParentResp{}
	gReq := &superAdminclient.SysApiCreateParentReq{}
	copier.Copy(gReq, req)
	gResp, err := l.svcCtx.SysApiService.CreateParent(l.ctx, gReq)
	if err != nil {
		l.Logger.Errorf("CreateParentLogic CreateParent,req:%+v ERR:%v", req, err)
		return
	}
	copier.Copy(resp, gResp)
	return
}
