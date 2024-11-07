package sysuserservicelogic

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
func (l *GetLogic) Get(in *sysclient.SysUserGetReq) (resp *sysclient.SysUserGetResp, err error) {
	resp = &sysclient.SysUserGetResp{
		SysUser: &sysclient.SysUser{},
	}
	qm := query.SysUser
	do := qm.WithContext(l.ctx)

	sysUser, err := do.Where(qm.ID.Eq(in.ID)).Preload(qm.SysUserInfo).Preload(qm.SysRoles).First()
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			err = errorx.DB_DATA_NOT_EXIST_ERROR
			return
		}
		l.Logger.Errorf("GetLogic.Get err:%v", err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	copier.Copy(&resp.SysUser, sysUser)
	return
}
