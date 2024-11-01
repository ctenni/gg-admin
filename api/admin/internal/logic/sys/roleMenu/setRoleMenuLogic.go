package roleMenu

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

type SetRoleMenuLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 设置角色菜单关联
func NewSetRoleMenuLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetRoleMenuLogic {
	userJwtInfoStr := ctx.Value("userJwtInfo")
	userJwtInfo := &jwtTool.UserJwtInfo{}
	err := json.Unmarshal([]byte(fmt.Sprintf("%s", userJwtInfoStr)), userJwtInfo)
	if err != nil {
		logc.Error(ctx, "从请求体的上下文中获取 userJwtInfo 失败 ", err.Error())
	} else {
		svcCtx.UserJwtInfo = userJwtInfo
	}

	return &SetRoleMenuLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SetRoleMenuLogic) SetRoleMenu(req *types.SetSysRoleMenuReq) (resp *types.SetSysRoleMenuResp, err error) {
	resp = &types.SetSysRoleMenuResp{}
	gReq := &sysclient.SetRoleMenuReq{}
	copier.Copy(gReq, req)
	gResp, err := l.svcCtx.SysRoleMenuService.SetRoleMenu(l.ctx, gReq)
	if err != nil {
		l.Logger.Errorf("SetRoleMenuLogic SetRoleMenu,req:%+v ERR:%v", req, err)
		return
	}
	copier.Copy(resp, gResp)
	return
}
