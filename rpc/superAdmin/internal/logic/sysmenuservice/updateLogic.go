package sysmenuservicelogic

import (
	"context"
	"gg-admin/common/errorx"
	"gg-admin/rpc/superAdmin/gen/query"
	"gg-admin/rpc/superAdmin/model"
	"github.com/jinzhu/copier"

	"gg-admin/rpc/superAdmin/internal/svc"
	"gg-admin/rpc/superAdmin/pb/superAdminclient"

	"github.com/zeromicro/go-zero/core/logx"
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

// 更新菜单
func (l *UpdateLogic) Update(in *superAdminclient.SysMenuUpdateReq) (resp *superAdminclient.SysMenuUpdateResp, err error) {
	resp = &superAdminclient.SysMenuUpdateResp{}

	sysMenu := &model.SysMenu{}
	copier.Copy(sysMenu, in)
	err = query.Q.Transaction(func(tx *query.Query) error {
		qm := tx.SysMenu
		qmb := tx.SysMenuBtn

		//替换菜单按钮关联数据
		err1 := qm.SysMenuBtns.Model(sysMenu).Replace(sysMenu.SysMenuBtns...)
		if err1 != nil {
			l.Logger.Errorf("UpdateMenuLogic UpdateMenu, 清除旧-菜单按钮-关联关系失败: ERR:%v", err)
			return err1
		}

		//更新菜单
		_, err1 = qm.Where(qm.ID.Eq(sysMenu.ID)).Updates(sysMenu)
		//如果parentId为0，则单独更新parentId
		if sysMenu.ParentID == 0 {
			_, err1 = qm.Where(qm.ID.Eq(sysMenu.ID)).Update(qm.ParentID, sysMenu.ParentID)
		}
		if err1 != nil {
			l.Logger.Errorf("UpdateMenuLogic UpdateMenu, 更新菜单失败: ERR:%v", err)
			return err1
		}
		//真实删除没有关联菜单id的数据
		err1 = qmb.DeleteRealMenuIDNoExist()
		if err1 != nil {
			l.Logger.Errorf("UpdateMenuLogic UpdateMenu, 删除旧-菜单按钮-关联关系失败: ERR:%v", err)
			return err1
		}
		return nil
	})

	if err != nil {
		l.Logger.Errorf("UpdateMenuLogic UpdateMenu, 更新菜单失败: ERR:%v", err)
		err = errorx.DB_OPERATE_U_ERROR
		return
	}
	return
}
