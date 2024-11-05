package systenantservicelogic

import (
	"context"
	"gg-admin/common/errorx"
	"gg-admin/rpc/sys/gen/query"

	"gg-admin/rpc/sys/internal/svc"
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
func (l *DeleteLogic) Delete(in *sysclient.SysTenantDeleteReq) (resp *sysclient.SysTenantDeleteResp, err error) {
	resp = &sysclient.SysTenantDeleteResp{}
	qm := query.SysTenant
	//如果租户下存在角色，则不允许删除
	sysTenants, err := qm.Where(qm.ID.In(in.IDs...)).Preload(qm.SysRoles).Find()
	if err != nil {
		l.Logger.Errorf("DeleteLogic Delete,获取租户失败: ERR:%v", err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	for _, v := range sysTenants {
		if v.SysRoles != nil && len(v.SysRoles) > 0 {
			l.Logger.Errorf("DeleteLogic Delete,租户下存在角色,ID:%v", v.ID)
			err = errorx.NewCustomError(errorx.TENANT_HAS_ROLE_ERROR.Code, errorx.TENANT_HAS_ROLE_ERROR.Msg+"-"+v.Name)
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
