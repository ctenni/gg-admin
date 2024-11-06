package systenantservicelogic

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

// 增
func (l *CreateLogic) Create(in *superAdminclient.SysTenantCreateReq) (resp *superAdminclient.SysTenantCreateResp, err error) {
	resp = &superAdminclient.SysTenantCreateResp{}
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
