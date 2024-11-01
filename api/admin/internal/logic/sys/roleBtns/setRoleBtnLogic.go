package roleBtns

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

type SetRoleBtnLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 设置角色按钮关联
func NewSetRoleBtnLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetRoleBtnLogic {
	userJwtInfoStr := ctx.Value("userJwtInfo")
	userJwtInfo := &jwtTool.UserJwtInfo{}
	err := json.Unmarshal([]byte(fmt.Sprintf("%s", userJwtInfoStr)), userJwtInfo)
	if err != nil {
		logc.Error(ctx, "从请求体的上下文中获取 userJwtInfo 失败 ", err.Error())
	} else {
		svcCtx.UserJwtInfo = userJwtInfo
	}

	return &SetRoleBtnLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SetRoleBtnLogic) SetRoleBtn(req *types.SysRoleBtnsSetRoleBtnReq) (resp *types.SysRoleBtnsSetRoleBtnResp, err error) {
	resp = &types.SysRoleBtnsSetRoleBtnResp{}
	gReq := &sysclient.SysRoleBtnsSetRoleBtnReq{}
	copier.Copy(gReq, req)
	gResp, err := l.svcCtx.SysRoleBtnsService.SetRoleBtn(l.ctx, gReq)
	if err != nil {
		l.Logger.Errorf("SetRoleBtnLogic SetRoleBtn,req:%+v ERR:%v", req, err)
		return
	}
	copier.Copy(resp, gResp)
	return
}
