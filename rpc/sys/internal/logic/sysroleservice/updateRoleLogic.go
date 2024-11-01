package sysroleservicelogic

import (
	"context"
	"gg-admin/rpc/sys/gen/query"
	"gg-admin/rpc/sys/model"
	"github.com/jinzhu/copier"

	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/pb/sysclient"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateRoleLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateRoleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateRoleLogic {
	return &UpdateRoleLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 更新
func (l *UpdateRoleLogic) UpdateRole(in *sysclient.UpdateRoleReq) (resp *sysclient.UpdateRoleResp, err error) {
	resp = &sysclient.UpdateRoleResp{}
	qm := query.SysRole
	m := &model.SysRole{}
	copier.Copy(m, in)
	_, err = qm.WithContext(l.ctx).Where(qm.ID.Eq(in.ID)).Updates(m)
	if err != nil {
		l.Logger.Errorf("UpdateRoleLogic UpdateRole, 更新角色失败: ERR:%v", err)
		return
	}
	return
}
