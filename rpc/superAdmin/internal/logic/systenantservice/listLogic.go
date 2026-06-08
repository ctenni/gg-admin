package systenantservicelogic

import (
	"context"
	"gg-admin/common/errorx"
	"gg-admin/rpc/superAdmin/gen/query"
	"github.com/jinzhu/copier"

	"gg-admin/rpc/superAdmin/internal/svc"
	"gg-admin/rpc/superAdmin/pb/superAdminclient"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListLogic {
	return &ListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 列表
func (l *ListLogic) List(in *superAdminclient.SysTenantListReq) (resp *superAdminclient.SysTenantListResp, err error) {
	resp = &superAdminclient.SysTenantListResp{
		List: make([]*superAdminclient.SysTenant, 0),
	}
	qm := query.SysTenant
	list, err := qm.Order(qm.CreatedAt.Desc()).Find()
	if err != nil {
		l.Logger.Errorf("ListLogic List,查询租户列表失败:in:%+v ERR:%v", in, err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	copier.Copy(&resp.List, &list)
	return
}
