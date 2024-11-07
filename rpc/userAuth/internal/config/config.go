package config

import (
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	zrpc.RpcServerConf
	JwtAuth     JwtAuthConf
	Mysql       MySQLConf
	CustomRedis CustomRedisConf
	MiniProgram MiniProgramConf
}

type JwtAuthConf struct {
	AccessSecret string
	AccessExpire int64
	Issuer       string
}
type MySQLConf struct {
	DS                       string `json:"ds"`
	MaxOpenConns             int    `json:"MaxOpenConns"`
	MaxIdleConns             int    `json:"MaxIdleConns"`
	ConnMaxIdleTime          int    `json:"ConnMaxIdleTime"`
	ConnMaxLifetime          int    `json:"ConnMaxLifetime"`
	SlowThresholdMillisecond int64  `json:"SlowThresholdMillisecond,default=1000"`
	LogLevel                 int64  `json:"LogLevel"`
}
type CustomRedisConf struct {
	redis.RedisConf
	KeyExpire int `json:"keyExpire"`
}
type MiniProgramConf struct {
	AppID     string `json:"appId"`
	AppSecret string `json:"appSecret"`
}
