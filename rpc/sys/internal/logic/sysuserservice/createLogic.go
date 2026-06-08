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
	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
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
			do := qm.WithContext(l.ctx)

			sysUserRoleDo := tx.SysUserRole.WithContext(l.ctx)

			qmUserInfo := tx.SysUserInfo
			userInfoDo := qmUserInfo.WithContext(l.ctx)

			//控制只能添加1个角色
			if len(in.RoleIDS) > 1 {
				l.Logger.Errorf("CreateLogic Create,in:%+v ERR:%v", in, "控制只能添加1个角色")
				return errorx.ROLE_MORE_THAN_ONE_ERROR
			}

			//根据系统类型和用户名查询用户数据，确保唯一性
			oldUser, err1 := do.Where(qm.SysType.Eq(in.SysType), qm.Mobile.Eq(in.Mobile)).First()
			if err1 == gorm.ErrRecordNotFound {

			} else if err1 != nil {
				l.Logger.Errorf("CreateLogic Create,in:%+v ERR:%v", in, err1)
				return errorx.DB_OPERATE_R_ERROR
			}
			//判断此系统类型的mobile账户是否存在
			if oldUser != nil && oldUser.ID > 0 {
				l.Logger.Errorf("CreateLogic Create,in:%+v ERR:%v", in, errorx.REGISTER_MOBILE_EXIST)
				return errorx.REGISTER_MOBILE_EXIST
			} else {
				oldUser = &model.SysUser{}
			}

			user := &model.SysUser{}

			//=====新的用户角色关联数据列表
			newUserRoles := make([]*model.SysUserRole, 0)

			//设置用户默认角色，角色ids中的第1个
			if len(in.RoleIDS) > 0 {
				user.RoleID = in.RoleIDS[0]
				for _, roleID := range in.RoleIDS {
					userRole := &model.SysUserRole{}
					userRole.RoleID = roleID
					newUserRoles = append(newUserRoles, userRole)
				}
			}

			//=====创建用户主表数据

			//设置系统类型
			user.SysType = in.SysType
			user.Mobile = in.Mobile
			//设置密码
			pwdMwStr := in.Mobile + in.Password + "gg-admin" + fmt.Sprintf("%d", in.SysType)
			user.Password, err1 = encryptTool.BcryptashPassword(pwdMwStr)
			if err1 != nil {
				l.Logger.Errorf("encryptTool.BcryptashPassword ERR:%v", err1)
				return err1
			}

			//设置用户状态
			user.Status = in.Status
			//创建用户
			err1 = do.Create(user)
			if err1 != nil {
				l.Logger.Errorf("UpdateLogic Update ,in:%+v ERR:%v", in, err1)
				err1 = errorx.DB_OPERATE_C_ERROR
				return err1
			}

			//设置用户角色关联关系
			//将新建的用户id设置到关联数据中
			for _, newUserRole := range newUserRoles {
				newUserRole.UserID = user.ID
			}
			sysUserRoleDo.Create(newUserRoles...)

			//=====创建用户信息表的数据
			userInfo := &model.SysUserInfo{}
			userInfo.UserID = user.ID
			userInfo.Nickname = in.Nickname
			userInfo.Age = in.Age
			userInfo.Sex = in.Sex
			userInfo.Avatar = in.Avatar
			userInfo.Email = in.Email
			userInfoDo.Create(userInfo)

			return nil
		})

	case model.SysTypeBusiness:

	case model.SysTypeUser:

	}
	return
}
