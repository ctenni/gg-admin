package sysrolemenuservicelogic

import (
	"context"
	"gg-admin/common/errorx"
	"gg-admin/rpc/sys/gen/query"
	"gg-admin/rpc/sys/model"

	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/pb/sysclient"

	"github.com/zeromicro/go-zero/core/logx"
)

type SetRoleMenuLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSetRoleMenuLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetRoleMenuLogic {
	return &SetRoleMenuLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *SetRoleMenuLogic) SetRoleMenu(in *sysclient.SetRoleMenuReq) (resp *sysclient.SetRoleMenuResp, err error) {
	resp = &sysclient.SetRoleMenuResp{}

	err = query.Q.Transaction(func(tx *query.Query) error {
		//删除旧数据
		qm := tx.SysRoleMenu
		do := qm.WithContext(l.ctx)

		oldList, err1 := do.Where(qm.RoleID.Eq(in.RoleID)).Find()
		if err1 != nil {
			l.Logger.Errorf("SetRoleBtnLogic SetRoleBtn,删除旧角色菜单失败: ERR:%v", err)
			return err1
		}
		for _, old := range oldList {
			err1 = do.DeleteRealByID(old.ID)
			if err1 != nil {
				l.Logger.Errorf("SetRoleBtnLogic SetRoleBtn,删除旧角色菜单失败: ERR:%v", err)
				return err1
			}
		}

		//插入新的角色菜单数据
		if len(in.MenuIDs) > 0 {
			for _, menuID := range in.MenuIDs {
				sysRsoleMenu := model.SysRoleMenu{
					RoleID: in.RoleID,
					MenuID: menuID,
				}
				err1 = do.Create(&sysRsoleMenu)
				if err1 != nil {
					logx.Errorf("SetRoleBtnLogic SetRoleBtn 创建角色菜单失败 in:%+v ERR:%v", in, err)
					return err1
				}
			}
		}
		return nil
	})
	if err != nil {
		l.Logger.Errorf("SetRoleBtnLogic SetRoleBtn,设置角色菜单失败: ERR:%v", err)
		err = errorx.DB_OPERATE_U_ERROR
		return
	}

	return
}
