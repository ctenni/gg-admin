package systenantservicelogic

import (
	"context"
	"gg-admin/common/errorx"
	"gg-admin/rpc/superAdmin/gen/query"

	"gg-admin/rpc/superAdmin/internal/svc"
	"gg-admin/rpc/superAdmin/pb/superAdminclient"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateLogic {
	return &UpdateLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 改
func (l *UpdateLogic) Update(in *superAdminclient.SysTenantUpdateReq) (resp *superAdminclient.SysTenantUpdateResp, err error) {
	resp = &superAdminclient.SysTenantUpdateResp{}
	qm := query.SysTenant
	_, err = qm.Where(qm.ID.Eq(in.ID)).Update(qm.Name, in.Name)
	if err != nil {
		l.Logger.Errorf("UpdateLogic Update,修改租户失败: in:%+v ERR:%v", in, err)
		err = errorx.DB_OPERATE_U_ERROR
		return
	}
	return
}
