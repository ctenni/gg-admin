package sysuserservicelogic

import (
	"context"
	"gg-admin/common/errorx"
	"gg-admin/rpc/sys/gen/query"
	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/pb/sysclient"
	"gorm.io/gorm"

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
func (l *DeleteLogic) Delete(in *sysclient.SysUserDeleteReq) (resp *sysclient.SysUserDeleteResp, err error) {
	resp = &sysclient.SysUserDeleteResp{}
	err = query.Q.Transaction(func(tx *query.Query) error {

		qm := tx.SysUser
		do := qm.WithContext(l.ctx)

		qmSysUserInfo := query.SysUserInfo
		qmSysUserInfoDo := qmSysUserInfo.WithContext(l.ctx)

		qmSysUserRole := query.SysUserRole
		qmSysUserRoleDo := qmSysUserRole.WithContext(l.ctx)

		//qmUserInfo := tx.SysUserInfo
		oldUser, err1 := do.Where(qm.ID.Eq(in.ID)).Preload(qm.SysUserInfo).Preload(qm.SysRoles).First()
		if err1 != nil {
			if err1 == gorm.ErrRecordNotFound {
				l.Logger.Errorf("DeleteLogic Delete,in:%+v ERR:%v", in, err1)
				err1 = errorx.DB_DATA_NOT_EXIST_ERROR
				return err1
			}
			l.Logger.Errorf("DeleteLogic Delete,in:%+v ERR:%v", in, err1)
			err1 = errorx.DB_OPERATE_R_ERROR
			return err1
		}
		_, err1 = do.Where(qm.ID.Eq(in.ID)).Delete()
		qmSysUserInfoDo.Delete(oldUser.SysUserInfo)

		qmSysUserRoleDo.Where(qmSysUserRole.UserID.In(oldUser.ID))
		if err1 != nil {
			l.Logger.Errorf("DeleteLogic Delete,in:%+v ERR:%v", in, err1)
			err1 = errorx.DB_OPERATE_D_ERROR
			return err1
		}
		return nil
	})
	if err != nil {
		l.Logger.Errorf("DeleteLogic Delete,in:%+v ERR:%v", in, err)
		return
	}
	return
}
