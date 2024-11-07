package sysroleservicelogic

import (
	"context"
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
func (l *DeleteLogic) Delete(in *sysclient.SysRoleDeleteReq) (resp *sysclient.SysRoleDeleteResp, err error) {
	resp = &sysclient.SysRoleDeleteResp{}
	qm := query.SysRole
	do := qm.WithContext(l.ctx)
	_, err = do.Where(qm.ID.Eq(in.ID)).Delete()
	if err != nil {
		l.Logger.Errorf("DeleteRoleLogic DeleteRole,删除角色失败: ERR:%v", err)
		return
	}
	return
}
