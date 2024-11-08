package sysuserservicelogic

import (
	"context"
	"fmt"
	"gg-admin/common/errorx"
	"gg-admin/common/tool/encryptTool"
	"gg-admin/rpc/sys/gen/query"
	"gorm.io/gorm"

	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/pb/sysclient"

	"github.com/zeromicro/go-zero/core/logx"
)

type ResetPasswordLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewResetPasswordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ResetPasswordLogic {
	return &ResetPasswordLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 重置密码
func (l *ResetPasswordLogic) ResetPassword(in *sysclient.SysUserResetPasswordReq) (resp *sysclient.SysUserResetPasswordResp, err error) {
	resp = &sysclient.SysUserResetPasswordResp{}

	qm := query.SysUser
	do := qm.WithContext(l.ctx)

	oldUser, err := do.Where(qm.ID.Eq(in.ID)).First()
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			err = errorx.DB_DATA_NOT_EXIST_ERROR
			return
		}
		l.Logger.Errorf("GetLogic.Get err:%v", err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	newPwdStr := oldUser.Mobile + "123456" + "gg-admin" + fmt.Sprintf("%d", oldUser.SysType)
	oldUser.Password, err = encryptTool.BcryptashPassword(newPwdStr)
	if err != nil {
		l.Logger.Errorf("encryptTool.BcryptashPassword ERR:%v", err)
		err = errorx.USER_PASSWORD_ENCRYPT_ERROR
		return
	}
	_, err = do.Select(qm.Password).Updates(oldUser)
	if err != nil {
		l.Logger.Errorf("更新用户密码失败 ERR:%v", err)
		err = errorx.DB_OPERATE_U_ERROR
		return
	}

	return
}
