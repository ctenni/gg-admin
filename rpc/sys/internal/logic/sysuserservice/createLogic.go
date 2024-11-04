package sysuserservicelogic

import (
	"context"
	"fmt"
	"gg-admin/common/errorx"
	"gg-admin/common/tool/encryptTool"
	"gg-admin/rpc/sys/gen/query"
	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/model"
	"gg-admin/rpc/sys/pb/sysclient"
	"gorm.io/gorm"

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

// 创建
func (l *CreateLogic) Create(in *sysclient.SysUserCreateReq) (resp *sysclient.SysUserCreateResp, err error) {
	resp = &sysclient.SysUserCreateResp{}
	//根据sysType 走不同的逻辑处理

	switch in.SysType {
	case model.SysTypePlatform:
		err = query.Q.Transaction(func(tx *query.Query) error {
			qm := tx.SysUser
			qmUserInfo := tx.SysUserInfo

			//根据系统类型和用户名查询用户数据，确保唯一性
			oldUser, err1 := qm.Where(qm.SysType.Eq(in.SysType), qm.Mobile.Eq(in.Mobile)).First()
			if err1 == gorm.ErrRecordNotFound {

			} else if err1 != nil {
				l.Logger.Errorf("CreateLogic Create,in:%+v ERR:%v", in, err)
				err1 = errorx.DB_OPERATE_R_ERROR
				return err1
			}

			if oldUser != nil && oldUser.ID > 0 {
				err1 = errorx.REGISTER_MOBILE_EXIST
				l.Logger.Errorf("CreateLogic Create,in:%+v ERR:%v", in, err1)
				return err1
			} else {
				oldUser = &model.SysUser{}
			}
			//设置用户信息表的数据
			oldUserInfo := &model.SysUserInfo{}
			oldUserInfo.Nickname = in.Nickname
			oldUserInfo.Age = in.Age
			oldUserInfo.Sex = in.Sex
			oldUserInfo.Avatar = in.Avatar
			oldUserInfo.Email = in.Email
			qmUserInfo.Create(oldUserInfo)

			//设置系统类型
			oldUser.SysType = in.SysType
			oldUser.Mobile = in.Mobile
			//设置密码
			pwdMwStr := in.Mobile + in.Password + "gg-admin" + fmt.Sprintf("%d", in.SysType)
			oldUser.Password, err1 = encryptTool.BcryptashPassword(pwdMwStr)
			if err1 != nil {
				l.Logger.Errorf("encryptTool.BcryptashPassword ERR:%v", err)
				return err1
			}
			//设置用户默认角色，角色ids中的第1个
			if len(in.RoleIDS) > 0 {
				oldUser.RoleID = in.RoleIDS[0]
			}
			//设置用户状态
			oldUser.Status = in.Status
			//创建用户
			err1 = qm.Create(oldUser)
			if err1 != nil {
				l.Logger.Errorf("UpdateLogic Update,in:%+v ERR:%v", in, err)
				err1 = errorx.DB_OPERATE_U_ERROR
				return err1
			}
			return nil
		})

	case model.SysTypeBusiness:

	case model.SysTypeUser:

	}
	return
}
