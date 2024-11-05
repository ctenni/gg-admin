package systenantservicelogic

import (
	"context"
	"gg-admin/common/errorx"
	"gg-admin/rpc/sys/gen/query"
	"github.com/jinzhu/copier"

	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/pb/sysclient"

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

// 查
func (l *GetLogic) Get(in *sysclient.SysTenantGetReq) (resp *sysclient.SysTenantGetResp, err error) {
	resp = &sysclient.SysTenantGetResp{
		SysTenant: &sysclient.SysTenant{},
	}
	qm := query.SysTenant
	sysTenant, err := qm.Where(qm.ID.Eq(in.ID)).First()
	if err != nil {
		l.Logger.Errorf("GetLogin Get in:%+v err:%v", in, err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	copier.Copy(&resp.SysTenant, sysTenant)
	return
}
