package casbinruleservicelogic

import (
	"context"
	"fmt"
	"gg-admin/common/errorx"

	"gg-admin/rpc/authHub/internal/svc"
	"gg-admin/rpc/authHub/pb/authHubClient"

	"github.com/zeromicro/go-zero/core/logx"
)

type CheckRbacLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCheckRbacLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CheckRbacLogic {
	return &CheckRbacLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// CheckRbac
func (l *CheckRbacLogic) CheckRbac(in *authHubClient.CheckRbacReq) (resp *authHubClient.CheckRbacResp, err error) {
	resp = &authHubClient.CheckRbacResp{}
	tenantId := fmt.Sprintf("%v", in.TenantID)
	roleId := fmt.Sprintf("%d", in.RoleID)
	//userId := fmt.Sprintf("%d", in.UserID)

	ok, err := l.svcCtx.CasbinRBAC.Enforce(tenantId, roleId, in.Path, in.Method)
	if err != nil {
		l.Logger.Errorf("CheckRbacLogic CheckRbac 鉴权失败 ERR:%v", err)
		err = errorx.CASBIN_RBAC_CHECK_API_AUTH_ERROR
		return
	}
	resp.Ok = ok
	return
}
