package config

import (
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	rest.RestConf
	JwtAuth        JwtAuthConf
	CustomRedis    CustomRedisConf
	ImportExcelCtl ImportExcelCtlConf
	SysRpc         zrpc.RpcClientConf
	SuperAdminRpc  zrpc.RpcClientConf
	UserAuthRpc    zrpc.RpcClientConf
}

type JwtAuthConf struct {
	AccessSecret string
	AccessExpire int
	Issuer       string
}

type CustomRedisConf struct {
	redis.RedisConf
	KeyExpire int `json:"keyExpire"`
}

type ImportExcelCtlConf struct {
	MasRows      int    `json:"masRows"`
	TemplatePath string `json:"templatePath"`
}
