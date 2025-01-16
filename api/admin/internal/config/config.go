package config

import (
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	rest.RestConf
	JwtAuth     JwtAuthConf
	CustomRedis CustomRedisConf
	//Mysql       MySQLConf

	ImportExcelCtl ImportExcelCtlConf
	SysRpc         zrpc.RpcClientConf
	SuperAdminRpc  zrpc.RpcClientConf
	UserAuthRpc    zrpc.RpcClientConf
	K8sApiRpc      zrpc.RpcClientConf
}

type JwtAuthConf struct {
	AccessSecret string
	AccessExpire int
	Issuer       string
}

//	type MySQLConf struct {
//		DS                       string `json:"ds"`
//		MaxOpenConns             int    `json:"MaxOpenConns"`
//		MaxIdleConns             int    `json:"MaxIdleConns"`
//		ConnMaxIdleTime          int    `json:"ConnMaxIdleTime"`
//		ConnMaxLifetime          int    `json:"ConnMaxLifetime"`
//		SlowThresholdMillisecond int64  `json:"SlowThresholdMillisecond,default=1000"`
//		LogLevel                 int64  `json:"LogLevel"`
//	}
type CustomRedisConf struct {
	redis.RedisConf
	KeyExpire int `json:"keyExpire"`
}

type ImportExcelCtlConf struct {
	MasRows      int    `json:"masRows"`
	TemplatePath string `json:"templatePath"`
}
