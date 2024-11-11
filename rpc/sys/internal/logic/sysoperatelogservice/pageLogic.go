package sysoperatelogservicelogic

import (
	"context"

	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/pb/sysclient"

	"github.com/zeromicro/go-zero/core/logx"
)

type PageLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PageLogic {
	return &PageLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 分页
func (l *PageLogic) Page(in *sysclient.SysOperateLogPageReq) (resp *sysclient.SysOperateLogPageResp, err error) {
	resp = &sysclient.SysOperateLogPageResp{}
	return
}
