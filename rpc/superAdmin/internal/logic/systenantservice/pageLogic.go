package systenantservicelogic

import (
	"context"
	"gg-admin/common/errorx"
	"gg-admin/rpc/superAdmin/gen/query"
	"github.com/jinzhu/copier"

	"gg-admin/rpc/superAdmin/internal/svc"
	"gg-admin/rpc/superAdmin/pb/superAdminclient"

	"github.com/zeromicro/go-zero/core/logx"
)

type PageLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PageLogic {
	return &PageLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 分页
func (l *PageLogic) Page(in *superAdminclient.SysTenantPageReq) (resp *superAdminclient.SysTenantPageResp, err error) {
	resp = &superAdminclient.SysTenantPageResp{
		List: make([]*superAdminclient.SysTenant, 0),
	}
	qm := query.SysTenant
	list, count, err := qm.Where(qm.Name.Like("%"+in.Name+"%")).Order(qm.CreatedAt.Desc()).FindByPage(int((in.PageNum-1)*in.PageSize), int(in.PageSize))
	if err != nil {
		l.Logger.Errorf("ListLogic List,查询租户列表失败:in:%+v ERR:%v", in, err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	copier.Copy(&resp.List, &list)
	resp.Total = count
	return
}
