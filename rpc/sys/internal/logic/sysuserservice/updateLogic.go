package sysuserservicelogic

import (
	"context"
	"gg-admin/common/errorx"
	"gg-admin/rpc/sys/gen/query"
	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/model"
	"gg-admin/rpc/sys/pb/sysclient"
	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
	"time"
)

type UpdateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateLogic {
	return &UpdateLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 修改信息
func (l *UpdateLogic) Update(in *sysclient.SysUserUpdateReq) (resp *sysclient.SysUserUpdateResp, err error) {
	resp = &sysclient.SysUserUpdateResp{}

	qm := query.SysUser
	do := qm.WithContext(l.ctx)
	qmUserInfo := query.SysUserInfo
	userInfoDo := qmUserInfo.WithContext(l.ctx)

	oldUser, err := do.Where(qm.ID.Eq(in.ID)).Preload(qm.SysUserInfo).Preload(qm.SysRoles).First()
	oldUserRoles := oldUser.SysRoles
	if oldUser.SysUserInfo == nil {
		oldUser.SysUserInfo = &model.SysUserInfo{}
	}
	//根据sysType 走不同的逻辑处理
	switch oldUser.SysType {
	case model.SysTypePlatform:
		err = query.Q.Transaction(func(tx *query.Query) error {
			//控制只能添加1个角色
			if len(in.RoleIDS) > 1 {
				l.Logger.Errorf("CreateLogic Create,in:%+v ERR:%v", in, "控制只能添加1个角色")
				return errorx.URMP_ROLE_MORE_THAN_ONE_ERROR
			}

			//=====这里先删除就的用户角色关联数据
			//再append

			err1 := qm.SysRoles.Model(oldUser).Delete(oldUserRoles...)

			//更新用户信息

			//=====如果用户状态设置为冻结，则将用户的jwt token添加到token的黑名单
			if in.Status == model.UserStatusFrozen {
				//TODO 将用户的所有token添加到token黑名单中
			}
			//=====新的用户角色关联数据列表
			newUserRoles := make([]*model.SysRole, 0)

			isHasRoleID := false
			for _, roleID := range in.RoleIDS {
				userRole := &model.SysRole{}
				userRole.CreatedAt = time.Now()
				userRole.UpdatedAt = time.Now()
				userRole.ID = roleID
				newUserRoles = append(newUserRoles, userRole)
				if roleID == oldUser.RoleID {
					isHasRoleID = true
				}
			}
			//=====如果角色ids中不包含用户当前的角色，则将用户的jwt token添加到token的黑名单
			if !isHasRoleID {
				//TODO 将用户的所有token添加到token黑名单中
			}

			//=====更新用户数据，及用户信息数据,及用户角色关联数据
			//设置用户默认角色，角色ids中的第1个
			oldUser.RoleID = in.RoleIDS[0]
			oldUser.Status = in.Status
			_, err1 = do.Select(qm.RoleID, qm.Status).Preload(qm.SysUserInfo).Updates(oldUser)
			//更新用户信息表的数据
			oldUserInfo, err1 := userInfoDo.Where(qmUserInfo.UserID.Eq(in.ID)).First()
			if err1 != nil {
				if err1 == gorm.ErrRecordNotFound {
					oldUserInfo = &model.SysUserInfo{}
				} else {
					l.Logger.Errorf("UpdateLogic Update,in:%+v ERR:%v", in, err)
					err1 = errorx.DB_OPERATE_U_ERROR
					return err1
				}

			}
			oldUserInfo.Nickname = in.Nickname
			oldUserInfo.Age = in.Age
			oldUserInfo.Sex = in.Sex
			oldUserInfo.Avatar = in.Avatar
			oldUserInfo.Email = in.Email
			oldUserInfo.UserID = in.ID
			userInfoDo.Where(qmUserInfo.UserID.Eq(in.ID)).Save(oldUserInfo)
			//追加用户角色关联数据，因为上边delete了，所以需要append
			qm.SysRoles.Model(oldUser).Append(newUserRoles...)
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

	if err != nil {
		l.Logger.Errorf("UpdateLogic Update,req:%+v ERR:%v", in, err)
		return
	}

	return
}
