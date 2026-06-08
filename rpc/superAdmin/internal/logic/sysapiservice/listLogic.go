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

// 列表api
func (l *ListLogic) List(in *superAdminclient.SysApiListReq) (resp *superAdminclient.SysApiListResp, err error) {
	resp = &superAdminclient.SysApiListResp{
		List: make([]*superAdminclient.SysApi, 0),
	}
	qm := query.SysApi
	list, err := qm.Find()
	if err != nil {
		l.Logger.Errorf("ListLogic List,获取api列表失败: ERR:%v", err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	copier.Copy(&resp.List, list)
	return
}
