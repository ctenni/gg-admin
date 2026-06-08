package sysapiservicelogic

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

// 分页api
func (l *PageLogic) Page(in *superAdminclient.SysApiPageReq) (resp *superAdminclient.SysApiPageResp, err error) {
	resp = &superAdminclient.SysApiPageResp{
		List: make([]*superAdminclient.SysApi, 0),
	}
	qm := query.SysApi
	list, total, err := qm.Where(qm.Path.Like("%"+in.Path+"%"), qm.Desc.Like("%"+in.Desc+"%"), qm.Method.Eq(in.Method)).FindByPage(int((in.PageNum-1)*in.PageSize), int(in.PageSize))
	if err != nil {
		l.Logger.Errorf("ListLogic List,查询api列表失败:in:%+v ERR:%v", in, err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	copier.Copy(&resp.List, &list)
	resp.Total = total
	return
}
