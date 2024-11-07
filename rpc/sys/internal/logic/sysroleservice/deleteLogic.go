package sysroleservicelogic

import (
	"context"
	"gg-admin/common/errorx"
	"gg-admin/rpc/sys/gen/query"
	"gorm.io/gorm"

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
	// 删除角色之前判断该角色是否已经绑定用户
	sysRole, err := do.Where(qm.ID.Eq(in.ID)).Preload(qm.SysUsers).First()
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			l.Logger.Errorf("DeleteLogic Delete,角色不存在: ERR:%v", err)
			err = errorx.ROLE_NOT_EXIST_ERROR
			return
		}
		l.Logger.Errorf("DeleteLogic Delete,获取角色失败: ERR:%v", err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	if sysRole.SysUsers != nil && len(sysRole.SysUsers) > 0 {
		l.Logger.Errorf("DeleteLogic Delete,角色下存在用户,ID:%v", in.ID)
		err = errorx.ROLE_HAS_USER_NOT_ALLOW_DELETE_ERROR
		return
	}
	_, err = do.Where(qm.ID.Eq(in.ID)).Delete()
	if err != nil {
		l.Logger.Errorf("DeleteRoleLogic DeleteRole,删除角色失败: ERR:%v", err)
		return
	}
	return
}
