package sysmenuservicelogic

import (
	"context"
	"gg-admin/rpc/sys/gen/query"
	"gg-admin/rpc/sys/model"

	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/pb/sysclient"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteMenuLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewDeleteMenuLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteMenuLogic {
	return &DeleteMenuLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 删除菜单
func (l *DeleteMenuLogic) DeleteMenu(in *sysclient.DeleteMenuReq) (resp *sysclient.DeleteMenuResp, err error) {
	resp = &sysclient.DeleteMenuResp{}
	m := query.SysMenu
	_, err = m.Where(m.ID.Eq(in.ID)).Delete(&model.SysMenu{})
	if err != nil {
		l.Logger.Errorf("DeleteMenuLogic DeleteMenu,删除菜单失败: ERR:%v", err)
		return
	}
	return
}
