package systenantservicelogic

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

// 查
func (l *GetLogic) Get(in *superAdminclient.SysTenantGetReq) (resp *superAdminclient.SysTenantGetResp, err error) {
	resp = &superAdminclient.SysTenantGetResp{
		SysTenant: &superAdminclient.SysTenant{},
	}
	qm := query.SysTenant
	sysTenant, err := qm.Where(qm.ID.Eq(in.ID)).First()
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			err = errorx.DB_DATA_NOT_EXIST_ERROR
			return
		}
		l.Logger.Errorf("GetLogin Get in:%+v err:%v", in, err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	copier.Copy(&resp.SysTenant, sysTenant)
	return
}
