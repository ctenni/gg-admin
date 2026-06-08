package sysoperatelogservicelogic

import (
	"context"
	"encoding/json"
	"gg-admin/common/errorx"
	"gg-admin/rpc/sys/gen/query"
	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/model"
	"gg-admin/rpc/sys/pb/sysclient"
	"github.com/jinzhu/copier"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateLogic {
	return &CreateLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 新增
func (l *CreateLogic) Create(in *sysclient.SysOperateLogCreateReq) (resp *sysclient.SysOperateLogCreateResp, err error) {
	resp = &sysclient.SysOperateLogCreateResp{}

	qm := query.SysOperateLog
	do := qm.WithContext(l.ctx)

	sysOperateLog := &model.SysOperateLog{}

	copier.Copy(sysOperateLog, in.SysOperateLog)

	//以/拆分url，获取倒数第二个值
	urlCuts := strings.Split(in.SysOperateLog.Url, "/")
	if len(urlCuts) > 2 {
		sysOperateLog.Title = urlCuts[len(urlCuts)-2]
	}
	sysOperateLog.OprTime = time.Now()

	//压缩json字符串
	jsonMap := map[string]any{}
	// 创建一个新的 bytes.Buffer 来存储压缩后的 JSON
	json.Unmarshal([]byte(sysOperateLog.Req), &jsonMap)
	// 使用 json.NewEncoder 将数据编码为压缩的 JSON
	bytes, _ := json.Marshal(&jsonMap)
	sysOperateLog.Req = string(bytes)

	//jsonMap = map[string]any{}
	//sysOperateLog.Resp = strings.Replace(sysOperateLog.Resp, "\\\\\\", "\\\\", -1)
	//json.Unmarshal([]byte(sysOperateLog.Resp), &jsonMap)
	//// 使用 json.NewEncoder 将数据编码为压缩的 JSON
	//bytes, _ = json.Marshal(&jsonMap)
	//sysOperateLog.Resp = string(bytes)

	err = do.Create(sysOperateLog)
	if err != nil {
		l.Logger.Errorf("CreateLogic Create 新增操作日志 in:%+v ERR:%v", in, err)
		err = errorx.DB_OPERATE_C_ERROR
		return
	}
	return
}
