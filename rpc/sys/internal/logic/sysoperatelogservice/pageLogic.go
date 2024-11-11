package sysoperatelogservicelogic

import (
	"context"
	"gg-admin/common/errorx"
	"gg-admin/rpc/sys/gen/query"
	"github.com/jinzhu/copier"
	"time"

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
func (l *PageLogic) Page(in *sysclient.SysOperateLogPageReq) (resp *sysclient.SysOperateLogPageResp, err error) {
	resp = &sysclient.SysOperateLogPageResp{}

	qm := query.SysOperateLog

	if len(in.Title) > 0 {
		qm.Where(qm.Title.Like("%" + in.Title + "%"))
	}
	if len(in.Nickname) > 0 {
		qm.Where(qm.Nickname.Like("%" + in.Nickname + "%"))
	}
	// url req resp

	if len(in.Url) > 0 {
		qm.Where(qm.Url.Like("%" + in.Url + "%"))
	}
	if len(in.Req) > 0 {
		qm.Where(qm.Req.Like("%" + in.Req + "%"))
	}
	if len(in.Resp) > 0 {
		qm.Where(qm.Resp.Like("%" + in.Resp + "%"))
	}

	if in.OprTimeStart != "" && in.OprTimeEnd != "" {
		OprTimeStart, err1 := time.Parse(time.RFC3339, in.OprTimeStart)
		OprTimeEnd, err1 := time.Parse(time.RFC3339, in.OprTimeEnd)
		if err1 != nil {
			l.Logger.Errorf("PageLogic Page in.OprTimeStart:%v in.OprTimeEnd:%v ERR:%v", in.OprTimeStart, in.OprTimeEnd, err1)
			return
		}
		qm.Where(qm.CreatedAt.Between(OprTimeStart, OprTimeEnd))
	}

	do := qm.WithContext(l.ctx)
	sysOperateLogs, count, err := do.FindByPage(int((in.PageNum-1)*in.PageSize), int(in.PageSize))
	if err != nil {
		l.Logger.Errorf("PageLogic Page,查询日志列表失败:in:%+v ERR:%v", in, err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	copier.Copy(&resp.List, sysOperateLogs)
	resp.Total = count
	return
}
