package sysmenuservicelogic

import (
	"context"
	"gg-admin/rpc/superAdmin/gen/query"
	"github.com/jinzhu/copier"

	"gg-admin/rpc/superAdmin/internal/svc"
	"gg-admin/rpc/superAdmin/pb/superAdminclient"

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

// 获取菜单列表
func (l *ListLogic) List(in *superAdminclient.SysMenuListReq) (resp *superAdminclient.SysMenuListResp, err error) {
	resp = &superAdminclient.SysMenuListResp{
		List: make([]*superAdminclient.SysMenu, 0),
	}

	qm := query.SysMenu
	list, err := qm.Order(qm.Sort).Where(qm.ParentID.Eq(0)).Preload(qm.Children.Order(qm.Sort)).Preload(qm.SysMenuBtns.Order(query.SysMenuBtn.CreatedAt)).Preload(qm.Children.SysMenuBtns.Order(query.SysMenuBtn.CreatedAt)).Find()
	copier.Copy(&resp.List, list)
	return
}
