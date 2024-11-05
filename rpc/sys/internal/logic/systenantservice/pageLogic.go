package systenantservicelogic

import (
	"context"
	"gg-admin/common/errorx"
	"gg-admin/rpc/sys/gen/query"
	"github.com/jinzhu/copier"

	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/pb/sysclient"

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
func (l *PageLogic) Page(in *sysclient.SysTenantPageReq) (resp *sysclient.SysTenantPageResp, err error) {
	resp = &sysclient.SysTenantPageResp{}
	qm := query.SysTenant
	list, count, err := qm.Where(qm.Name.Like("%"+in.Name+"%")).FindByPage(int((in.PageNum-1)*in.PageSize), int(in.PageSize))
	if err != nil {
		l.Logger.Errorf("ListLogic List,查询租户列表失败:in:%+v ERR:%v", in, err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	copier.Copy(&resp.List, &list)
	resp.Total = count
	return
}
