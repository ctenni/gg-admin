package sysmenuservicelogic

import (
	"context"
	"gg-admin/rpc/sys/gen/query"
	"github.com/jinzhu/copier"

	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/pb/sysclient"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetMenuListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetMenuListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetMenuListLogic {
	return &GetMenuListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetMenuListLogic) GetMenuList(in *sysclient.GetMenuListReq) (resp *sysclient.GetMenuListResp, err error) {
	resp = &sysclient.GetMenuListResp{
		List: make([]*sysclient.SysMenu, 0),
	}
	m := query.SysMenu
	list, err := m.Order(m.Sort).Where(m.ParentID.Eq(0)).Preload(m.Children.Order(m.Sort)).Find()
	copier.Copy(&resp.List, list)
	return
}
