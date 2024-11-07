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
	resp = &sysclient.SysRoleGetMenuBtnResp{}

	qm := query.SysRole
	do := qm.WithContext(l.ctx)
	rst, err := do.Where(qm.ID.Eq(in.RoleID)).Preload(qm.SysMenuBtns.Order(query.SysMenuBtn.ID)).First()
	if err != nil {
		l.Logger.Errorf("GetRoleMenuBtnLogic GetRoleMenuBtn,获取角色菜单失败: ERR:%v", err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	copier.Copy(&resp.SysMenuBtns, rst.SysMenuBtns)
	return
}
