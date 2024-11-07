package sysroleservicelogic

import (
	"context"
	"gg-admin/rpc/sys/gen/query"
	"github.com/jinzhu/copier"

	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/pb/sysclient"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListLogic {
	return &ListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取列表
func (l *ListLogic) List(in *sysclient.SysRoleListReq) (resp *sysclient.SysRoleListResp, err error) {
	resp = &sysclient.SysRoleListResp{
		List: make([]*sysclient.SysRole, 0),
	}

	qm := query.SysRole
	do := qm.WithContext(l.ctx)

	rst, err := do.Preload(qm.Children).Preload(qm.SysMenus).Preload(qm.SysUsers).Find()
	if err != nil {
		l.Logger.Errorf("GetRoleListLogic GetRoleList,获取角色列表失败: ERR:%v", err)
		return
	}
	copier.Copy(&resp.List, rst)
	return
}
