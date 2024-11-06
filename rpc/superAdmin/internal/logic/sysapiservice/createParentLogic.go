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

type CreateParentLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateParentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateParentLogic {
	return &CreateParentLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 新增api父级
func (l *CreateParentLogic) CreateParent(in *superAdminclient.SysApiCreateParentReq) (resp *superAdminclient.SysApiCreateParentResp, err error) {
	resp = &superAdminclient.SysApiCreateParentResp{}
	qm := query.SysApi
	sysApi := &model.SysApi{}
	copier.Copy(sysApi, in)
	err = qm.Create(sysApi)
	if err != nil {
		l.Logger.Errorf("CreateParentLogic CreateParent,req:%+v ERR:%v", in, err)
		err = errorx.DB_OPERATE_C_ERROR
		return
	}
	copier.Copy(resp, sysApi)
	return
}
