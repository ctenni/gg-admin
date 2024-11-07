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

type GetMenuBtnLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetMenuBtnLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetMenuBtnLogic {
	return &GetMenuBtnLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取角色按钮
func (l *GetMenuBtnLogic) GetMenuBtn(in *sysclient.SysRoleGetMenuBtnReq) (resp *sysclient.SysRoleGetMenuBtnResp, err error) {
	resp = &sysclient.SysRoleGetMenuBtnResp{
		SysMenuBtns: make([]*sysclient.SysMenuBtn, 0),
	}

	//qm := query.SysRole
	//do := qm.WithContext(l.ctx)
	//rst, err := do.Where(qm.ID.Eq(in.RoleID)).Preload(qm.SysMenuBtns.Order(query.SysMenuBtn.ID)).First()
	//if err != nil {
	//	l.Logger.Errorf("GetRoleMenuBtnLogic GetRoleMenuBtn,获取角色菜单失败: ERR:%v", err)
	//	err = errorx.DB_OPERATE_R_ERROR
	//	return
	//}
	//copier.Copy(&resp.SysMenuBtns, rst.SysMenuBtns)

	qmSysRoleBtn := query.SysRoleBtn
	qmSysRoleBtnDo := qmSysRoleBtn.WithContext(l.ctx)
	//因为菜单没有进行租户隔离
	//这里查询role的时候要添加tenantID条件，查询菜单的时候要忽略掉租户ID
	sysMenuBtns := make([]model.SysMenuBtn, 0)
	//先获取tenantID隔离的角色菜单关联数据
	sysRoleBtns, err := qmSysRoleBtnDo.Where(qmSysRoleBtn.MenuID.Eq(in.MenuID), qmSysRoleBtn.RoleID.Eq(in.RoleID)).Find()
	if len(sysRoleBtns) <= 0 {
		err = errorx.DB_DATA_NOT_EXIST_ERROR
		return
	}
	if err != nil {
		l.Logger.Errorf("GetRoleMenuBtnLogic GetRoleMenuBtn,获取角色菜单失败: ERR:%v", err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	btnIdS := make([]any, 0)
	for _, sysRoleBtn := range sysRoleBtns {
		btnIdS = append(btnIdS, sysRoleBtn.BtnID)
	}
	//通过上边的关联菜单ids，查询菜单数据
	sql := "select * from " + query.SysMenuBtn.TableName() + " where " + query.SysMenuBtn.MenuID.ColumnName().String() + "= ? and " + query.SysMenuBtn.ID.ColumnName().String() + " in (?)"
	rst := l.svcCtx.Db.Raw(sql, sysRoleBtns[0].MenuID, btnIdS).Scan(&sysMenuBtns)
	if rst.Error != nil {
		l.Logger.Errorf("GetRoleMenuLogic GetRoleMenu,获取角色菜单失败: ERR:%v", rst.Error)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	copier.Copy(&resp.SysMenuBtns, sysMenuBtns)
	return
}
