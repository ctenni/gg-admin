package sysroleservicelogic

import (
	"context"
	"gg-admin/common/errorx"
	"gg-admin/rpc/sys/gen/query"
	"github.com/jinzhu/copier"
	"gorm.io/gorm"

	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/pb/sysclient"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetLogic {
	return &GetLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取详情
func (l *GetLogic) Get(in *sysclient.SysRoleGetReq) (resp *sysclient.SysRoleGetResp, err error) {
	resp = &sysclient.SysRoleGetResp{
		SysRole: &sysclient.SysRole{},
	}
	qm := query.SysRole
	do := qm.WithContext(l.ctx)
	sysRole, err := do.Where(qm.ID.Eq(in.ID)).First()
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			err = errorx.DB_DATA_NOT_EXIST_ERROR
			return
		}
		l.Logger.Errorf("GetLogic Get,获取角色失败: ERR:%v", err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	copier.Copy(&resp.SysRole, sysRole)
	return
}
