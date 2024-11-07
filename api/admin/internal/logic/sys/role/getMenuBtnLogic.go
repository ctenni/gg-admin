package role

import (
	"context"
	"fmt"
	"gg-admin/common/jwtTool"
	"gg-admin/rpc/sys/pb/sysclient"
	"github.com/jinzhu/copier"
	"github.com/zeromicro/go-zero/core/logc"

	"gg-admin/api/admin/internal/svc"
	"gg-admin/api/admin/internal/types"

	"encoding/json"
	"github.com/zeromicro/go-zero/core/logx"
)

type GetMenuBtnLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取角色菜单按钮权限
func NewGetMenuBtnLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetMenuBtnLogic {
	userJwtInfoStr := ctx.Value("userJwtInfo")
	userJwtInfo := &jwtTool.UserJwtInfo{}
	err := json.Unmarshal([]byte(fmt.Sprintf("%s", userJwtInfoStr)), userJwtInfo)
	if err != nil {
		logc.Error(ctx, "从请求体的上下文中获取 userJwtInfo 失败 ", err.Error())
	} else {
		svcCtx.UserJwtInfo = userJwtInfo
	}

	return &GetMenuBtnLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetMenuBtnLogic) GetMenuBtn(req *types.SysRoleGetMenuBtnReq) (resp *types.SysRoleGetMenuBtnResp, err error) {
	resp = &types.SysRoleGetMenuBtnResp{}
	gReq := &sysclient.SysRoleGetMenuBtnReq{}
	copier.Copy(gReq, req)
	gResp, err := l.svcCtx.SysRoleService.GetMenuBtn(l.ctx, gReq)
	if err != nil {
		l.Logger.Errorf("GetMenuBtnLogic GetMenuBtn,req:%+v ERR:%v", req, err)
		return
	}
	copier.Copy(resp, gResp)
	return
}
