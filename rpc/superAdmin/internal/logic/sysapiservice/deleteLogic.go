package sysapiservicelogic

import (
	"context"
	"gg-admin/common/errorx"
	"gg-admin/rpc/superAdmin/gen/query"

	"gg-admin/rpc/superAdmin/internal/svc"
	"gg-admin/rpc/superAdmin/pb/superAdminclient"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteLogic {
	return &DeleteLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 删除api
func (l *DeleteLogic) Delete(in *superAdminclient.SysApiDeleteReq) (resp *superAdminclient.SysApiDeleteResp, err error) {
	resp = &superAdminclient.SysApiDeleteResp{}
	qm := query.SysApi
	_, err = qm.Where(qm.ID.In(in.IDs...)).Delete()
	if err != nil {
		l.Logger.Errorf("DeleteLogic Delete,删除api失败: ERR:%v", err)
		err = errorx.DB_OPERATE_D_ERROR
		return
	}
	return
}
