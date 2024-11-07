package sysroleservicelogic

import (
	"context"
	"gg-admin/common/errorx"
	"gg-admin/rpc/sys/gen/query"
	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/model"
	"gg-admin/rpc/sys/pb/sysclient"
	"github.com/jinzhu/copier"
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

	qmSysRoleMenu := query.SysRoleMenu
	qmSysRoleMenuDo := qmSysRoleMenu.WithContext(l.ctx)

	//因为菜单没有进行租户隔离
	//这里查询role的时候要添加tenantID条件，查询菜单的时候要忽略掉租户ID
	sysMenus := make([]model.SysMenu, 0)
	//先获取tenantID隔离的角色菜单关联数据
	sysRoleMenus, err := qmSysRoleMenuDo.Where(qmSysRoleMenu.RoleID.Eq(in.RoleID)).Find()
	if len(sysRoleMenus) <= 0 {
		err = errorx.DB_DATA_NOT_EXIST_ERROR
		return
	}
	if err != nil {
		l.Logger.Errorf("GetRoleMenuLogic GetRoleMenu,获取角色菜单失败: ERR:%v", err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	menuIdS := make([]any, 0)
	for _, sysRoleMenu := range sysRoleMenus {
		menuIdS = append(menuIdS, sysRoleMenu.MenuID)
	}
	//通过上边的关联菜单ids，查询菜单数据
	sql := "select * from " + query.SysMenu.TableName() + " where " + query.SysMenu.ID.ColumnName().String() + " in (?)"
	rst := l.svcCtx.Db.Raw(sql, menuIdS).Scan(&sysMenus)
	if rst.Error != nil {
		l.Logger.Errorf("GetRoleMenuLogic GetRoleMenu,获取角色菜单失败: ERR:%v", rst.Error)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	copier.Copy(&resp.SysMenus, sysMenus)
	return
}
