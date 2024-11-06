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

type DeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 租户删除
func NewDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteLogic {
	userJwtInfoStr := ctx.Value("userJwtInfo")
	userJwtInfo := &jwtTool.UserJwtInfo{}
	err := json.Unmarshal([]byte(fmt.Sprintf("%s", userJwtInfoStr)), userJwtInfo)
	if err != nil {
		logc.Error(ctx, "从请求体的上下文中获取 userJwtInfo 失败 ", err.Error())
	} else {
		svcCtx.UserJwtInfo = userJwtInfo
	}

	return &DeleteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteLogic) Delete(req *types.SysTenantDeleteReq) (resp *types.SysTenantDeleteResp, err error) {
	resp = &types.SysTenantDeleteResp{}
	gReq := &superAdminclient.SysTenantDeleteReq{}
	copier.Copy(gReq, req)
	gResp, err := l.svcCtx.SysTenantService.Delete(l.ctx, gReq)
	if err != nil {
		l.Logger.Errorf("DeleteLogic Delete,req:%+v ERR:%v", req, err)
		return
	}
	copier.Copy(resp, gResp)
	return
}
