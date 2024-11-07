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

type GetLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetLogic {
	return &GetLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取菜单
func (l *GetLogic) Get(in *superAdminclient.SysMenuGetReq) (resp *superAdminclient.SysMenuGetResp, err error) {
	resp = &superAdminclient.SysMenuGetResp{
		SysMenu: &superAdminclient.SysMenu{
			SysMenuBtns: make([]*superAdminclient.SysMenuBtn, 0),
		},
	}

	qm := query.SysMenu
	rst, err := qm.Where(qm.ID.Eq(in.ID)).First()
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			err = errorx.DB_DATA_NOT_EXIST_ERROR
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
