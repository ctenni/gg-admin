package sysmenuservicelogic

import (
	"context"
	"gg-admin/common/errorx"
	"gg-admin/rpc/superAdmin/gen/query"
	"github.com/jinzhu/copier"
	"gorm.io/gorm"

	"gg-admin/rpc/superAdmin/internal/svc"
	"gg-admin/rpc/superAdmin/pb/superAdminclient"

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
func (l *GetMenuLogic) GetMenu(in *superAdminclient.GetMenuReq) (resp *superAdminclient.GetMenuResp, err error) {
	resp = &superAdminclient.GetMenuResp{
		SysMenu: &superAdminclient.SysMenu{
			SysMenuBtns: make([]*superAdminclient.SysMenuBtn, 0),
		},
	}
	qm := query.SysMenu
	rst, err := qm.Where(qm.ID.Eq(in.ID)).First()
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return
		}
		l.Logger.Errorf("GetMenuLogic GetMenu,获取菜单失败: ERR:%v", err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	//获取菜单下级按钮
	rst2, err := qm.SysMenuBtns.Model(rst).Find()
	copier.Copy(&resp.SysMenu, rst)
	copier.Copy(&resp.SysMenu.SysMenuBtns, rst2)
	return
}
