package user

import (
	"context"
	"fmt"
	"gg-admin/common/jwtTool"
	"gg-admin/rpc/sys/pb/sysclient"
	"github.com/jinzhu/copier"
	"github.com/zeromicro/go-zero/core/logc"

	"gg-admin/api/admin/internal/svc"
	"gg-admin/api/admin/internal/types"

	"encoding/json"
	"github.com/zeromicro/go-zero/core/logx"
)

type GetMenuLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取用户菜单
func NewGetMenuLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetMenuLogic {
	userJwtInfoStr := ctx.Value("userJwtInfo")
	userJwtInfo := &jwtTool.UserJwtInfo{}
	err := json.Unmarshal([]byte(fmt.Sprintf("%s", userJwtInfoStr)), userJwtInfo)
	if err != nil {
		logc.Error(ctx, "从请求体的上下文中获取 userJwtInfo 失败 ", err.Error())
	} else {
		svcCtx.UserJwtInfo = userJwtInfo
	}

	return &GetMenuLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetMenuLogic) GetMenu(req *types.SysUserGetMenuReq) (resp *types.SysUserGetMenuResp, err error) {
	resp = &types.SysUserGetMenuResp{}
	gReq := &sysclient.SysUserGetMenuReq{}
	copier.Copy(gReq, req)
	gReq.UserID = l.svcCtx.UserJwtInfo.ID
	gReq.RoleID = l.svcCtx.UserJwtInfo.RoleID
	gResp, err := l.svcCtx.SysUserService.GetMenu(l.ctx, gReq)
	if err != nil {
		l.Logger.Errorf("GetMenuLogic GetMenu,req:%+v ERR:%v", req, err)
		return
	}
	copier.Copy(resp, gResp)
	return
}
