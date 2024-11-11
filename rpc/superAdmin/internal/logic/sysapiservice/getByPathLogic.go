package sysapiservicelogic

import (
	"context"
	"gg-admin/common/errorx"
	"gg-admin/rpc/superAdmin/gen/query"
	"github.com/jinzhu/copier"
	"gorm.io/gorm"

	"gg-admin/rpc/superAdmin/internal/svc"
	"gg-admin/rpc/superAdmin/pb/superAdminclient"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetByPathLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetByPathLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetByPathLogic {
	return &GetByPathLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 通过path获取api
func (l *GetByPathLogic) GetByPath(in *superAdminclient.SysApiGetByPathReq) (resp *superAdminclient.SysApiGetByPathResp, err error) {
	resp = &superAdminclient.SysApiGetByPathResp{}

	qm := query.SysApi
	sysApi, err := qm.Where(qm.Path.Eq(in.Path)).First()
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return
		}
		l.Logger.Errorf("GetByPathLogic GetByPath,获取api失败: ERR:%v", err)
		err = errorx.DB_OPERATE_R_ERROR
		return
	}
	copier.Copy(&resp.SysApi, sysApi)
	return
}
