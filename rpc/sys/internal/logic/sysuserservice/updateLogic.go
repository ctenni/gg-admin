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
	qmUserInfo := query.SysUserInfo
	oldUser, err := qm.Where(qm.ID.Eq(in.ID)).Preload(qm.SysUserInfo).First()
	if oldUser.SysUserInfo == nil {
		oldUser.SysUserInfo = &model.SysUserInfo{}
	}
	//根据sysType 走不同的逻辑处理
	switch oldUser.SysType {
	case model.SysTypePlatform:
		err = query.Q.Transaction(func(tx *query.Query) error {
			//更新用户信息
			//更新用户角色
			//设置用户信息表的数据
			oldUserInfo, err1 := qmUserInfo.Where(qmUserInfo.UserID.Eq(in.ID)).First()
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
			qmUserInfo.Where(qmUserInfo.UserID.Eq(in.ID)).Save(oldUserInfo)

			//更新用户数据，及用户信息数据

			//设置用户默认角色，角色ids中的第1个
			oldUser.RoleID = in.RoleIDS[0]
			oldUser.Status = in.Status
			_, err1 = qm.Select(qm.RoleID, qm.Status).Preload(qm.SysUserInfo).Updates(oldUser)
			if err1 != nil {
				l.Logger.Errorf("UpdateLogic Update,in:%+v ERR:%v", in, err)
				err1 = errorx.DB_OPERATE_U_ERROR
				return err1
			}

			//如果用户状态设置为冻结，则将用户的jwt token添加到token的黑名单

			//如果角色ids中不包含用户当前的角色，则将用户的jwt token添加到token的黑名单
			isHasRoleID := false
			for _, roleID := range in.RoleIDS {
				if roleID == oldUser.RoleID {
					isHasRoleID = true
				}
			}
			if !isHasRoleID {
				//TODO 将用户的所有token添加到token黑名单中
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
