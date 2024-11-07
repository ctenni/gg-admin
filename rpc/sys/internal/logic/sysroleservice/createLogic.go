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

type CreateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateLogic {
	return &CreateLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 新增
func (l *CreateLogic) Create(in *sysclient.SysRoleCreateReq) (resp *sysclient.SysRoleCreateResp, err error) {
	resp = &sysclient.SysRoleCreateResp{}
	qm := query.SysRole
	do := qm.WithContext(l.ctx)
	m := &model.SysRole{}
	copier.Copy(m, in)
	err = do.Create(m)
	if err != nil {
		l.Logger.Errorf("CreateRoleLogic CreateRole 创建角色失败 in:%+v ERR:%v", in, err)
		return
	}
	return
}
