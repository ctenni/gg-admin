package sysuserservicelogic

import (
	"context"
	"gg-admin/rpc/sys/gen/query"
	"github.com/jinzhu/copier"

	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/pb/sysclient"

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

// 获取列表
func (l *ListLogic) List(in *sysclient.SysUserListReq) (resp *sysclient.SysUserListResp, err error) {
	resp = &sysclient.SysUserListResp{
		List: make([]*sysclient.SysUser, 0),
	}
	qm := query.SysUser
	if in.Mobile != "" {
		qm.Where(qm.Mobile.Like("%" + in.Mobile + "%"))
	}
	if in.Status != 0 {
		qm.Where(qm.Status.Eq(in.Status))
	}
	if in.Nickname != "" {
		qm.Where(query.SysUserInfo.Nickname.Like("%" + in.Nickname + "%"))
	}
	if in.Email != "" {
		qm.Where(query.SysUserInfo.Email.Like("%" + in.Email + "%"))
	}
	list, err := qm.Preload(qm.SysRoles).Find()
	copier.Copy(&resp.List, list)
	return
}
