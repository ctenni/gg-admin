package osTool

import (
	"github.com/zeromicro/go-zero/core/logx"
	"os"
)

/*
获取当前程序绝对路径
*/
func GetPwdAbsolutePath() (absPwd string) {
	//打印当前绝对路径
	absPwd, _ = os.Getwd()
	logx.Info("", "打印当前绝对路径", absPwd)
	return
}
