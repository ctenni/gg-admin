package sysrolebtnsservicelogic

import (
	"context"
	"gg-admin/common/errorx"
	"gg-admin/rpc/sys/gen/query"
	"gg-admin/rpc/sys/model"

	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/pb/sysclient"

	"github.com/zeromicro/go-zero/core/logx"
)

type SetRoleBtnLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSetRoleBtnLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetRoleBtnLogic {
	return &SetRoleBtnLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *SetRoleBtnLogic) SetRoleBtn(in *sysclient.SysRoleBtnsSetRoleBtnReq) (resp *sysclient.SysRoleBtnsSetRoleBtnResp, err error) {
	resp = &sysclient.SysRoleBtnsSetRoleBtnResp{}

	err = query.Q.Transaction(func(tx *query.Query) error {
		//删除旧数据
		qm := tx.SysRoleBtns
		oldList, err1 := qm.Where(qm.RoleID.Eq(in.RoleID)).Find()
		if err1 != nil {
			l.Logger.Errorf("SetRoleBtnLogic SetRoleBtn,删除旧角色按钮失败: ERR:%v", err)
			return err1
		}
		for _, old := range oldList {
			err1 = qm.DeleteRealByID(old.ID)
			if err1 != nil {
				l.Logger.Errorf("SetRoleBtnLogic SetRoleBtn,删除旧角色按钮失败: ERR:%v", err)
				return err1
			}
		}

		//插入新的角色按钮数据
		if len(in.BtnIDs) > 0 {
			for _, btnId := range in.BtnIDs {
				sysRoleBtn := model.SysRoleBtns{
					MenuID: in.MenuID,
					RoleID: in.RoleID,
					BtnID:  btnId,
				}
				err1 = qm.Create(&sysRoleBtn)
				if err1 != nil {
					logx.Errorf("SetRoleBtnLogic SetRoleBtn 创建角色按钮失败 in:%+v ERR:%v", in, err)
					return err1
				}
			}
		}
		return nil
	})
	if err != nil {
		l.Logger.Errorf("SetRoleBtnLogic SetRoleBtn,设置角色按钮失败: ERR:%v", err)
		err = errorx.DB_OPERATE_U_ERROR
		return
	}
	return
}
