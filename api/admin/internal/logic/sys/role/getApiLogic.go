package role

import (
	"context"
	"fmt"
	"gg-admin/common/jwtTool"
	"gg-admin/rpc/authHub/pb/authHubClient"
	"github.com/jinzhu/copier"
	"github.com/zeromicro/go-zero/core/logc"
	"strconv"

	"gg-admin/api/admin/internal/svc"
	"gg-admin/api/admin/internal/types"

	"encoding/json"
	"github.com/zeromicro/go-zero/core/logx"
)

type GetApiLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取角色api权限
func NewGetApiLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetApiLogic {
	userJwtInfoStr := ctx.Value("userJwtInfo")
	userJwtInfo := &jwtTool.UserJwtInfo{}
	err := json.Unmarshal([]byte(fmt.Sprintf("%s", userJwtInfoStr)), userJwtInfo)
	if err != nil {
		logc.Error(ctx, "从请求体的上下文中获取 userJwtInfo 失败 ", err.Error())
	} else {
		svcCtx.UserJwtInfo = userJwtInfo
	}

	return &GetApiLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetApiLogic) GetApi(req *types.SysRoleGetApiReq) (resp *types.SysRoleGetApiResp, err error) {
	resp = &types.SysRoleGetApiResp{}
	gReq := &authHubClient.SysRoleGetApiReq{}
	//l.ctx中的tenantId为准
	copier.Copy(gReq, req)
	gReq.TenantID, err = strconv.ParseInt(fmt.Sprintf("%+v", l.ctx.Value("tenantID")), 10, 64)
	if err != nil {
		l.Logger.Errorf("GetApiLogic GetApi,tenantID:%+v ERR:%v", l.ctx.Value("tenantID"), err)
		return
	}
	gResp, err := l.svcCtx.CasbinRuleService.GetRoleApi(l.ctx, gReq)
	if err != nil {
		l.Logger.Errorf("GetApiLogic GetApi,req:%+v ERR:%v", req, err)
		return
	}
	copier.Copy(resp, gResp)
	return
}
