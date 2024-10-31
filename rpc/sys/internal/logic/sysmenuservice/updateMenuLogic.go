package sysmenuservicelogic

import (
	"context"
	"gg-admin/rpc/sys/gen/query"
	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/model"
	"gg-admin/rpc/sys/pb/sysclient"
	"github.com/jinzhu/copier"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateMenuLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateMenuLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateMenuLogic {
	return &UpdateMenuLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 更新菜单
func (l *UpdateMenuLogic) UpdateMenu(in *sysclient.UpdateMenuReq) (resp *sysclient.UpdateMenuResp, err error) {
	resp = &sysclient.UpdateMenuResp{}

	m := query.SysMenu
	sysMenu := &model.SysMenu{}
	copier.Copy(sysMenu, in)
	_, err = m.Where(m.ID.Eq(sysMenu.ID)).Updates(sysMenu)
	if err != nil {
		l.Logger.Errorf("UpdateMenuLogic UpdateMenu, 更新菜单失败: ERR:%v", err)
		return
	}
	return
}
