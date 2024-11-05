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
	qmDo := qm.WithContext(l.ctx)
	if in.Mobile != "" {
		qmDo = qmDo.Where(qm.Mobile.Like("%" + in.Mobile + "%"))
	}
	if in.Status != 0 {
		qmDo = qmDo.Where(qm.Status.Eq(in.Status))
	}
	//右联查询用户信息表，模糊查询用户昵称和邮箱
	if in.Nickname != "" && in.Email != "" {
		qmDo = qmDo.RightJoin(query.SysUserInfo, query.SysUserInfo.UserID.EqCol(query.SysUser.ID), query.SysUserInfo.Nickname.Like("%"+in.Nickname+"%"), query.SysUserInfo.Email.Like("%"+in.Email+"%"))
	} else if in.Nickname != "" {
		qmDo = qmDo.RightJoin(query.SysUserInfo, query.SysUserInfo.UserID.EqCol(query.SysUser.ID), query.SysUserInfo.Nickname.Like("%"+in.Nickname+"%"))
	} else if in.Email != "" {
		qmDo = qmDo.RightJoin(query.SysUserInfo, query.SysUserInfo.UserID.EqCol(query.SysUser.ID), query.SysUserInfo.Email.Like("%"+in.Nickname+"%"))
	}
	//分页获取数据
	list, count, err := qmDo.Preload(qm.SysUserInfo).Preload(qm.SysRoles).FindByPage(int((in.PageNum-1)*in.PageSize), int(in.PageSize))
	copier.Copy(&resp.List, list)
	resp.Total = count
	return
}
