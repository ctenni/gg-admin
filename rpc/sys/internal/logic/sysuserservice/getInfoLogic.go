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

type GetInfoLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetInfoLogic {
	return &GetInfoLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取当前用户信息
func (l *GetInfoLogic) GetInfo(in *sysclient.SysUserGetInfoReq) (resp *sysclient.SysUserGetInfoResp, err error) {
	resp = &sysclient.SysUserGetInfoResp{
		SysUser: &sysclient.SysUser{},
	}

	qm := query.SysUser
	qmDo := qm.WithContext(l.ctx)

	user, err := qmDo.Where(qm.ID.Eq(in.UserID)).Preload(qm.SysUserInfo).Preload(qm.SysRole).Preload(qm.SysRoles).First()
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			err = errorx.DB_DATA_NOT_EXIST_ERROR
			return
		}
		l.Logger.Errorf("GetInfoLogic.GetInfo err:%v", err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	copier.Copy(&resp.SysUser, user)
	return
}
