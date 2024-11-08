package sysuserservicelogic

import (
	"context"
	"fmt"
	"gg-admin/common/errorx"
	"gg-admin/common/tool/encryptTool"
	"gg-admin/rpc/sys/gen/query"

	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/pb/sysclient"

	"github.com/zeromicro/go-zero/core/logx"
)

type ChangePasswordLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewChangePasswordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChangePasswordLogic {
	return &ChangePasswordLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 修改密码
func (l *ChangePasswordLogic) ChangePassword(in *sysclient.ChangePasswordReq) (resp *sysclient.ChangePasswordResp, err error) {
	resp = &sysclient.ChangePasswordResp{}

	qm := query.SysUser
	do := qm.WithContext(l.ctx)

	sysUser, err := do.GetByID(in.UserID)
	if err != nil {
		l.Logger.Errorf("ChangePasswordLogic ChangePassword,查询用户失败,req:%+v ERR:%v", in, err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	//比较旧密码是否匹配
	pwdMwStr := sysUser.Mobile + in.OldPassword + "gg-admin" + fmt.Sprintf("%d", sysUser.SysType)
	if !encryptTool.BcryptashCheckPassword(pwdMwStr, sysUser.Password) {
		l.Logger.Errorf("ChangePasswordLogic ChangePassword,旧密码不匹配,req:%+v ERR:%v", in, err)
		err = errorx.USER_OLD_PASSWORD_NOT_MATCH_ERROR
		return
	}
	//设置新密码
	newPwdMwStr := sysUser.Mobile + in.NewPassword + "gg-admin" + fmt.Sprintf("%d", sysUser.SysType)
	newHashPwd, err := encryptTool.BcryptashPassword(newPwdMwStr)
	if err != nil {
		l.Logger.Errorf("ChangePasswordLogic ChangePassword,加密新密码失败,req:%+v ERR:%v", in, err)
		err = errorx.USER_PASSWORD_ENCRYPT_ERROR
		return
	}
	_, err = do.Where(qm.ID.Eq(sysUser.ID)).Update(qm.Password, newHashPwd)
	if err != nil {
		l.Logger.Errorf("ChangePasswordLogic ChangePassword,修改密码失败,req:%+v ERR:%v", in, err)
		err = errorx.DB_OPERATE_U_ERROR
		return
	}

	return
}
