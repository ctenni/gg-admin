package sysroleservicelogic

import (
	"context"
	"gg-admin/rpc/sys/gen/query"

	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/pb/sysclient"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteRoleLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewDeleteRoleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteRoleLogic {
	return &DeleteRoleLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 删除
func (l *DeleteRoleLogic) DeleteRole(in *sysclient.DeleteRoleReq) (resp *sysclient.DeleteRoleResp, err error) {
	resp = &sysclient.DeleteRoleResp{}
	qm := query.SysRole
	_, err = qm.Where(qm.ID.Eq(in.ID)).Delete()
	if err != nil {
		l.Logger.Errorf("DeleteRoleLogic DeleteRole,删除角色失败: ERR:%v", err)
		return
	}
	return
}
