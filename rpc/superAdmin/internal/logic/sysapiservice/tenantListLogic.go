package sysapiservicelogic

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

// 获取租户api列表
func (l *TenantListLogic) TenantList(in *superAdminclient.SysApiTenantListReq) (resp *superAdminclient.SysApiTenantListResp, err error) {
	resp = &superAdminclient.SysApiTenantListResp{}

	qm := query.SysApi
	sysApis, err := qm.Where(qm.Desc.Neq(model.SysApiDescSuperAdmin)).Find()
	if err != nil {
		l.Logger.Errorf("TenantListLogic TenantList,获取菜单失败: ERR:%v", err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	copier.Copy(&resp.List, sysApis)
	return
}
