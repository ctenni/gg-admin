package sysoperatelogservicelogic

import (
	"context"
	"gg-admin/common/errorx"
	"gg-admin/rpc/sys/gen/query"

	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/pb/sysclient"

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

// 删除
func (l *DeleteLogic) Delete(in *sysclient.SysOperateLogDeleteReq) (resp *sysclient.SysOperateLogDeleteResp, err error) {
	resp = &sysclient.SysOperateLogDeleteResp{}

	qm := query.SysOperateLog
	do := qm.WithContext(l.ctx)
	_, err = do.Where(qm.ID.In(in.Ids...)).Delete()
	if err != nil {
		l.Logger.Errorf("DeleteLogic Delete 删除操作日志 in:%+v ERR:%v", in, err)
		err = errorx.DB_OPERATE_D_ERROR
		return
	}
	return
}
