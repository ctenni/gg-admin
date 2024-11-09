package sysmenuservicelogic

import (
	"context"
	"gg-admin/common/errorx"
	"gg-admin/rpc/superAdmin/gen/query"
	"gg-admin/rpc/sys/model"
	"github.com/jinzhu/copier"

	"gg-admin/rpc/superAdmin/internal/svc"
	"gg-admin/rpc/superAdmin/pb/superAdminclient"

	"github.com/zeromicro/go-zero/core/logx"
)

type TenantListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewTenantListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TenantListLogic {
	return &TenantListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取租户菜单列表
func (l *TenantListLogic) TenantList(in *superAdminclient.SysMenuTenantListReq) (resp *superAdminclient.SysMenuTenantListResp, err error) {
	resp = &superAdminclient.SysMenuTenantListResp{
		List: make([]*superAdminclient.SysMenu, 0),
	}

	qm := query.SysMenu
	sysMenus, err := qm.Where(qm.DefaultMenu.Neq(model.SysMenuDefaultMenuSuperAdmin)).Find()
	if err != nil {
		l.Logger.Errorf("TenantListLogic TenantList,获取菜单失败: ERR:%v", err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	copier.Copy(&resp.List, sysMenus)
	return
}
