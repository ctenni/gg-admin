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

type GetRoleMenuLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetRoleMenuLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetRoleMenuLogic {
	return &GetRoleMenuLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取角色菜单
func (l *GetRoleMenuLogic) GetRoleMenu(in *sysclient.GetRoleMenuReq) (resp *sysclient.GetRoleMenuResp, err error) {
	resp = &sysclient.GetRoleMenuResp{
		SysMenus: make([]*sysclient.SysMenu, 0),
	}
	qm := query.SysRole
	rst, err := qm.Where(qm.ID.Eq(in.RoleID)).Preload(qm.SysMenus.Order(query.SysMenu.Sort)).First()
	if err != nil {
		l.Logger.Errorf("GetRoleMenuLogic GetRoleMenu,获取角色菜单失败: ERR:%v", err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	copier.Copy(&resp.SysMenus, rst.SysMenus)
	return
}
