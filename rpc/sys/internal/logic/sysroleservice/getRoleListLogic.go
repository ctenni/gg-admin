package sysroleservicelogic

import (
	"context"
	"gg-admin/rpc/sys/gen/query"
	"github.com/jinzhu/copier"

	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/pb/sysclient"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetRoleListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetRoleListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetRoleListLogic {
	return &GetRoleListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取列表
func (l *GetRoleListLogic) GetRoleList(in *sysclient.GetRoleListReq) (resp *sysclient.GetRoleListResp, err error) {
	resp = &sysclient.GetRoleListResp{
		List: make([]*sysclient.SysRole, 0),
	}
	m := query.SysRole
	rst, err := m.Preload(m.Children).Preload(m.SysMenus).Preload(m.SysUsers).Find()
	if err != nil {
		l.Logger.Errorf("GetRoleListLogic GetRoleList,获取角色列表失败: ERR:%v", err)
		return
	}
	copier.Copy(&resp.List, rst)
	return
}
