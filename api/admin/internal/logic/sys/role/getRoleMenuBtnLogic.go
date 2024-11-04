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

type GetRoleMenuBtnLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取角色菜单按钮权限
func NewGetRoleMenuBtnLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetRoleMenuBtnLogic {
	userJwtInfoStr := ctx.Value("userJwtInfo")
	userJwtInfo := &jwtTool.UserJwtInfo{}
	err := json.Unmarshal([]byte(fmt.Sprintf("%s", userJwtInfoStr)), userJwtInfo)
	if err != nil {
		logc.Error(ctx, "从请求体的上下文中获取 userJwtInfo 失败 ", err.Error())
	} else {
		svcCtx.UserJwtInfo = userJwtInfo
	}

	return &GetRoleMenuBtnLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetRoleMenuBtnLogic) GetRoleMenuBtn(req *types.GetRoleMenuBtnReq) (resp *types.GetRoleMenuBtnResp, err error) {
	resp = &types.GetRoleMenuBtnResp{}
	gReq := &sysclient.GetRoleMenuBtnReq{}
	copier.Copy(gReq, req)
	gResp, err := l.svcCtx.SysRoleService.GetRoleMenuBtn(l.ctx, gReq)
	if err != nil {
		l.Logger.Errorf("GetRoleMenuBtnLogic GetRoleMenuBtn,req:%+v ERR:%v", req, err)
		return
	}
	copier.Copy(resp, gResp)
	return
}
