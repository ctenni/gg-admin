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

// 更新api
func (l *UpdateLogic) Update(in *superAdminclient.SysApiUpdateReq) (resp *superAdminclient.SysApiUpdateResp, err error) {
	resp = &superAdminclient.SysApiUpdateResp{}
	qm := query.SysApi
	sysApi := &model.SysApi{}
	copier.Copy(sysApi, in)
	_, err = qm.Updates(sysApi)
	if err != nil {
		l.Logger.Errorf("UpdateLogic Update,req:%+v ERR:%v", in, err)
		err = errorx.DB_OPERATE_U_ERROR
		return
	}
	return
}
