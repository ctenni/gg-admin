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

type GetRoleMenuBtnLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetRoleMenuBtnLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetRoleMenuBtnLogic {
	return &GetRoleMenuBtnLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取角色按钮
func (l *GetRoleMenuBtnLogic) GetRoleMenuBtn(in *sysclient.GetRoleMenuBtnReq) (resp *sysclient.GetRoleMenuBtnResp, err error) {
	resp = &sysclient.GetRoleMenuBtnResp{
		SysMenuBtns: make([]*sysclient.SysMenuBtn, 0),
	}
	qm := query.SysRole
	rst, err := qm.Where(qm.ID.Eq(in.RoleID)).Preload(qm.SysMenuBtns.Order(query.SysMenuBtn.ID)).First()
	if err != nil {
		l.Logger.Errorf("GetRoleMenuBtnLogic GetRoleMenuBtn,获取角色菜单失败: ERR:%v", err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	copier.Copy(&resp.SysMenuBtns, rst.SysMenuBtns)
	return
}
