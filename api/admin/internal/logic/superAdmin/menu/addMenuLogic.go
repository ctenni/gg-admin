package menu

import (
	"context"
	"fmt"
	"gg-admin/api/admin/internal/types"
	"gg-admin/common/jwtTool"
	"gg-admin/rpc/superAdmin/pb/superAdminclient"
	"github.com/jinzhu/copier"
	"github.com/zeromicro/go-zero/core/logc"

	"gg-admin/api/admin/internal/svc"

	"encoding/json"
	"github.com/zeromicro/go-zero/core/logx"
)

type AddMenuLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 添加菜单
func NewAddMenuLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddMenuLogic {
	userJwtInfoStr := ctx.Value("userJwtInfo")
	userJwtInfo := &jwtTool.UserJwtInfo{}
	err := json.Unmarshal([]byte(fmt.Sprintf("%s", userJwtInfoStr)), userJwtInfo)
	if err != nil {
		logc.Error(ctx, "从请求体的上下文中获取 userJwtInfo 失败 ", err.Error())
	} else {
		svcCtx.UserJwtInfo = userJwtInfo
	}

	return &AddMenuLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AddMenuLogic) AddMenu(req *types.AddMenuReq) (resp *types.AddMenuResp, err error) {
	resp = &types.AddMenuResp{}
	gReq := &superAdminclient.AddMenuReq{}
	copier.Copy(gReq, req)
	gResp, err := l.svcCtx.SysMenuService.AddMenu(l.ctx, gReq)
	if err != nil {
		l.Logger.Errorf("AddMenuLogic AddMenu,req:%+v ERR:%v", req, err)
		return
	}
	copier.Copy(resp, gResp)
	return
}
