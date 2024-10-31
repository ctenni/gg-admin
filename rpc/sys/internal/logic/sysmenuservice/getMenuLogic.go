package sysmenuservicelogic

import (
	"context"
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

// 获取菜单
func (l *GetMenuLogic) GetMenu(in *sysclient.GetMenuReq) (resp *sysclient.GetMenuResp, err error) {
	resp = &sysclient.GetMenuResp{
		SysMenu: &sysclient.SysMenu{},
	}
	m := query.SysMenu
	rst, err := m.Where(m.ID.Eq(in.ID)).First()
	if err != nil {
		l.Logger.Errorf("GetMenuLogic GetMenu,获取菜单失败: ERR:%v", err)
		return
	}
	copier.Copy(resp.SysMenu, rst)
	return
}
