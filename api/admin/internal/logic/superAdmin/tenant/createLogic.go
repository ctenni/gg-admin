package tenant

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

type CreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 租户新增
func NewCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateLogic {
	userJwtInfoStr := ctx.Value("userJwtInfo")
	userJwtInfo := &jwtTool.UserJwtInfo{}
	err := json.Unmarshal([]byte(fmt.Sprintf("%s", userJwtInfoStr)), userJwtInfo)
	if err != nil {
		logc.Error(ctx, "从请求体的上下文中获取 userJwtInfo 失败 ", err.Error())
	} else {
		svcCtx.UserJwtInfo = userJwtInfo
	}

	return &CreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateLogic) Create(req *types.SysTenantCreateReq) (resp *types.SysTenantCreateResp, err error) {
	resp = &types.SysTenantCreateResp{}
	gReq := &superAdminclient.SysTenantCreateReq{}
	copier.Copy(gReq, req)
	gResp, err := l.svcCtx.SysTenantService.Create(l.ctx, gReq)
	if err != nil {
		l.Logger.Errorf("CreateLogic Create,req:%+v ERR:%v", req, err)
		return
	}
	copier.Copy(resp, gResp)
	return
}
