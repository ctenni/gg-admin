package menu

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

type GetMenuListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取菜单列表
func NewGetMenuListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetMenuListLogic {
	userJwtInfoStr := ctx.Value("userJwtInfo")
	userJwtInfo := &jwtTool.UserJwtInfo{}
	err := json.Unmarshal([]byte(fmt.Sprintf("%s", userJwtInfoStr)), userJwtInfo)
	if err != nil {
		logc.Error(ctx, "从请求体的上下文中获取 userJwtInfo 失败 ", err.Error())
	} else {
		svcCtx.UserJwtInfo = userJwtInfo
	}

	return &GetMenuListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetMenuListLogic) GetMenuList(req *types.GetMenuListReq) (resp *types.GetMenuListResp, err error) {
	resp = &types.GetMenuListResp{}
	gReq := &superAdminclient.GetMenuListReq{}
	copier.Copy(gReq, req)
	gResp, err := l.svcCtx.SysMenuService.GetMenuList(l.ctx, gReq)
	if err != nil {
		l.Logger.Errorf("GetMenuListLogic GetMenuList,req:%+v ERR:%v", req, err)
		return
	}
	copier.Copy(resp, gResp)
	return
}
