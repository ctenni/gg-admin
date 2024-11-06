package sysapiservicelogic

import (
	"context"
	"gg-admin/common/errorx"
	"gg-admin/rpc/superAdmin/gen/query"
	"github.com/jinzhu/copier"

	"gg-admin/rpc/superAdmin/internal/svc"
	"gg-admin/rpc/superAdmin/pb/superAdminclient"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListParentLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListParentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListParentLogic {
	return &ListParentLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取api父级列表
func (l *ListParentLogic) ListParent(in *superAdminclient.SysApiListParentReq) (resp *superAdminclient.SysApiListParentResp, err error) {
	resp = &superAdminclient.SysApiListParentResp{
		List: make([]*superAdminclient.SysApi, 0),
	}
	qm := query.SysApi
	list, err := qm.WithContext(l.ctx).Where(qm.ParentID.Eq(0)).Find()
	if err != nil {
		l.Logger.Errorf("ListParentLogic ListParent,req:%+v ERR:%v", in, err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	copier.Copy(&resp.List, list)
	return
}
