package systenantservicelogic

import (
	"context"
	"gg-admin/common/errorx"
	"gg-admin/rpc/superAdmin/gen/query"
	"gg-admin/rpc/superAdmin/internal/svc"
	"gg-admin/rpc/superAdmin/pb/superAdminclient"
	"gg-admin/rpc/sys/pb/sysclient"
	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteLogic {
	return &DeleteLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 删
func (l *DeleteLogic) Delete(in *superAdminclient.SysTenantDeleteReq) (resp *superAdminclient.SysTenantDeleteResp, err error) {
	resp = &superAdminclient.SysTenantDeleteResp{}
	qm := query.SysTenant

	//如果租户下存在角色，则不允许删除
	sysTenants, err := qm.Where(qm.ID.In(in.IDs...)).Find()
	if err != nil || len(sysTenants) == 0 {
		l.Logger.Errorf("DeleteLogic Delete,获取租户失败: ERR:%v", err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	for _, sysTenant := range sysTenants {
		//判断租户下角色是否为空，不为空不允许删除
		gResp, err1 := l.svcCtx.SysRoleService.GetRoleListByTenantId(l.ctx, &sysclient.SysRoleGetListByTenantIdReq{TenantId: sysTenant.ID})
		if err1 != nil {
			l.Logger.Errorf("DeleteLogic Delete,获取租户角色失败: ERR:%v", err1)
			err = errorx.DB_OPERATE_R_ERROR
			return
		}
		if gResp.List != nil && len(gResp.List) > 0 {
			l.Logger.Errorf("DeleteLogic Delete,租户下存在角色,ID:%v", sysTenant.ID)
			err = errorx.NewCustomError(errorx.TENANT_HAS_ROLE_ERROR.Code, sysTenant.Name+" "+errorx.TENANT_HAS_ROLE_ERROR.Msg+"《"+gResp.List[0].Name+"》")
			return
		}
	}
	_, err = qm.Delete(sysTenants...)
	if err != nil {
		l.Logger.Errorf("DeleteLogic Delete,删除租户失败: ERR:%v", err)
		err = errorx.DB_OPERATE_D_ERROR
		return
	}
	return
}
