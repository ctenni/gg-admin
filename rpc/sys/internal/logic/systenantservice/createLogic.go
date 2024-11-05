package systenantservicelogic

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

// 增
func (l *CreateLogic) Create(in *sysclient.SysTenantCreateReq) (resp *sysclient.SysTenantCreateResp, err error) {
	resp = &sysclient.SysTenantCreateResp{}
	qm := query.SysTenant
	sysTenant := &model.SysTenant{}
	copier.Copy(sysTenant, in)
	err = qm.Create(sysTenant)
	if err != nil {
		l.Logger.Errorf("CreateLogic Create,req:%+v ERR:%v", in, err)
		err = errorx.DB_OPERATE_C_ERROR
		return
	}
	return
}
