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

// 更新
func (l *UpdateLogic) Update(in *sysclient.SysRoleUpdateReq) (resp *sysclient.SysRoleUpdateResp, err error) {
	resp = &sysclient.SysRoleUpdateResp{}

	qm := query.SysRole
	do := qm.WithContext(l.ctx)

	m := &model.SysRole{}
	copier.Copy(m, in)
	_, err = do.WithContext(l.ctx).Where(qm.ID.Eq(in.ID)).Updates(m)
	if err != nil {
		l.Logger.Errorf("UpdateRoleLogic UpdateRole, 更新角色失败: ERR:%v", err)
		return
	}
	return
}
