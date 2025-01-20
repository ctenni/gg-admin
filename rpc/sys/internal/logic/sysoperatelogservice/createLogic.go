package sysoperatelogservicelogic

import (
	"context"
	"encoding/json"
	"fmt"
	"gg-admin/common/errorx"
	"gg-admin/rpc/sys/gen/query"
	"gg-admin/rpc/sys/internal/svc"
	"gg-admin/rpc/sys/model"
	"gg-admin/rpc/sys/pb/sysclient"
	"github.com/jinzhu/copier"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"log/slog"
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

	//测试获取redis分布式锁，超时释放锁，并进行事务回滚
	ctx, _ := context.WithTimeout(l.ctx, 5*time.Second)
	result := tryAcquire(l.svcCtx.CustomRedis.Redis, "fbsLock-tx-rollback-test1", "fbsLock-tx-rollback-test1", 0)
	if result {
		query.Q.Transaction(func(tx *query.Query) error {
			txQm := tx.SysOperateLog
			txChan := make(chan struct{})
			go func() {
				solSli := make([]*model.SysOperateLog, 0)
				for i := 1; i < 3; i++ {
					sol := &model.SysOperateLog{
						Title:   "测试事务回滚" + fmt.Sprintf("%d", i),
						OprTime: time.Now(),
						Req:     "测试事务回滚",
					}
					solSli = append(solSli, sol)
				}
				txQm.CreateInBatches(solSli, 2)
				//slog.Info("txQm事务批量插入ok，15秒后向通道中发送信号！这个操作会出发ctx.Done，抛出err给事务，出发事务回滚")
				//time.Sleep(time.Second * 15)
				slog.Info("txQm事务批量插入ok，2秒后向通道中发送信号！")
				time.Sleep(time.Second * 2)
				txChan <- struct{}{}
			}()
			select {
			case <-ctx.Done():
				err = ctx.Err()
				slog.Info("上下文超时，实物回滚，释放锁", "err", err)
				return err
			case <-txChan:
				slog.Info("sql限时内完成，事务不回滚，释放锁")
				return nil
			}
		})
		//defer cancelFunc()
		defer releaselock(l.svcCtx.CustomRedis.Redis, "fbsLock-tx-rollback-test1", "fbsLock-tx-rollback-test1")
	}

	return
}

func releaselock(rdClient *redis.Redis, key, value string) (err error) {
	//删除锁
	script := `
	if redis.call("GET", KEYS[1]) == ARGV[1] then
		return redis.call("DEL", KEYS[1])
	else
		return 0
	end
	`
	result, err := rdClient.Eval(script, []string{key}, value)
	slog.Info("", "result", result, "err", err)
	return
}

/*
此函数的要Release函数中的不同的lua脚本配合使用
*/
// Acquire 设置锁
func tryAcquire(rdClient *redis.Redis, key, value string, timeout int) (result bool) {
	//set如果不存在 此代码要配合 Release函数中删除锁的lua脚本使用
	//如果不删除，下边的代码是
	result, err := rdClient.SetnxEx(key, value, timeout)

	//set方式 此代码要配合 Release函数中删除锁的lua脚本使用 保留锁,用修改其值的方式的lua脚本呢使用
	//result = true
	//_, err := lock.Client.Set(ctx, lock.Key, lock.Value, lock.Timeout).Result()

	if err != nil {
		fmt.Println("Error acquiring lock:", err)
		return false
	}
	return result
}
