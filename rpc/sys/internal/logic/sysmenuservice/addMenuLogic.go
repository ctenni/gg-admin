package sysmenuservicelogic

import (
	"context"
	"gg-admin/common/errorx"
	"gg-admin/rpc/sys/gen/query"
	"gg-admin/rpc/sys/model"
	"github.com/jinzhu/copier"

	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/pb/sysclient"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddMenuLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewAddMenuLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddMenuLogic {
	return &AddMenuLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 新增菜单
func (l *AddMenuLogic) AddMenu(in *sysclient.AddMenuReq) (resp *sysclient.AddMenuResp, err error) {
	resp = &sysclient.AddMenuResp{}

	sysMenu := &model.SysMenu{}
	copier.Copy(sysMenu, in)
	err = query.Q.Transaction(func(tx *query.Query) error {
		m := tx.SysMenu
		if err1 := m.Create(sysMenu); err != nil {
			return err1
		}
		return nil
	})
	if err != nil {
		logx.Errorf("AddMenuLogic AddMenu, 新增菜单失败: ERR:%v", err)
		err = errorx.DB_OPERATE_C_ERROR
		return
	}
	copier.Copy(resp, sysMenu)
	return
}
