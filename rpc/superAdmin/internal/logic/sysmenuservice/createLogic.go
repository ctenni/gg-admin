package sysmenuservicelogic

import (
	"context"
	"gg-admin/common/errorx"
	"gg-admin/rpc/superAdmin/gen/query"
	"gg-admin/rpc/superAdmin/model"
	"github.com/jinzhu/copier"

	"gg-admin/rpc/superAdmin/internal/svc"
	"gg-admin/rpc/superAdmin/pb/superAdminclient"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateLogic {
	return &CreateLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 新增菜单
func (l *CreateLogic) Create(in *superAdminclient.SysMenuCreateReq) (resp *superAdminclient.SysMenuCreateResp, err error) {
	resp = &superAdminclient.SysMenuCreateResp{}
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
