package sysmenuservicelogic

import (
	"context"
	"gg-admin/common/errorx"
	"gg-admin/rpc/sys/gen/query"
	"gg-admin/rpc/sys/model"

	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/pb/sysclient"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteMenuLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewDeleteMenuLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteMenuLogic {
	return &DeleteMenuLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 删除菜单
func (l *DeleteMenuLogic) DeleteMenu(in *sysclient.DeleteMenuReq) (resp *sysclient.DeleteMenuResp, err error) {
	resp = &sysclient.DeleteMenuResp{}

	qm := query.SysMenu
	qmb := query.SysMenuBtns

	err = query.Q.Transaction(func(tx *query.Query) error {
		//删除菜单
		_, err1 := qm.Where(qm.ID.Eq(in.ID)).Delete(&model.SysMenu{})
		if err1 != nil {
			l.Logger.Errorf("DeleteMenuLogic DeleteMenu,删除菜单失败: ERR:%v", err)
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
		l.Logger.Errorf("DeleteMenuLogic DeleteMenu,删除菜单失败: ERR:%v", err)
		err = errorx.DB_OPERATE_D_ERROR
		return
	}
	return
}
