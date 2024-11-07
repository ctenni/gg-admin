package sysroleservicelogic

import (
	"context"
	"gg-admin/common/errorx"
	"gg-admin/rpc/sys/gen/query"
	"github.com/jinzhu/copier"

	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/pb/sysclient"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetMenuLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetMenuLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetMenuLogic {
	return &GetMenuLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取角色菜单
func (l *GetMenuLogic) GetMenu(in *sysclient.SysRoleGetMenuReq) (resp *sysclient.SysRoleGetMenuResp, err error) {
	resp = &sysclient.SysRoleGetMenuResp{}

	qm := query.SysRole
	do := qm.WithContext(l.ctx)

	rst, err := do.Where(qm.ID.Eq(in.RoleID)).Preload(qm.SysMenus.Order(query.SysMenu.Sort)).First()
	if err != nil {
		l.Logger.Errorf("GetRoleMenuLogic GetRoleMenu,获取角色菜单失败: ERR:%v", err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	copier.Copy(&resp.SysMenus, rst.SysMenus)
	return
}
