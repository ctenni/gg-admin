package middleware

import (
	"gg-admin/api/admin/internal/config"
	"gg-admin/common/jwtTool"
	"gg-admin/rpc/authHub/model"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"net/http"
	"strconv"
)

type CheckJwtBlackMiddleware struct {
	redisClient *redis.Redis
	c           config.Config
}

func NewCheckJwtBlackMiddleware(c config.Config, redisClient *redis.Redis) *CheckJwtBlackMiddleware {
	return &CheckJwtBlackMiddleware{
		redisClient: redisClient,
		c:           c,
	}
}

func (m *CheckJwtBlackMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tokenStr := r.Header.Get("Authorization")
		//logx.Debugf("tokenStr:%v", tokenStr)

		//解析token为 jwtUserInfo
		jwtmc, userJwtInfo, err := jwtTool.ExtractClaims(tokenStr, m.c.JwtAuth.AccessSecret, m.c.JwtAuth.Issuer)
		if err != nil {
			logx.Errorf("token解析异常：jwtmc:%+v,jwtInfo:%+v,err:%v", jwtmc, userJwtInfo, err)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		redisKey := "gg-admin:login:jwtBlackList:" + strconv.FormatInt(userJwtInfo.TokenID, 10)
		redisStr, err1 := m.redisClient.Get(redisKey)
		if err1 != nil {
			logx.Error(r.Context(), "从 redis 中获取 jwt_blacklist 失败 ", err1.Error())
		} else {
			logx.Debugf("从 redis 中获取 jwt_blacklist 成功 key:%v,val:%+v", redisKey, redisStr)
			if redisStr == strconv.FormatInt(model.SysUserTokenStatusFrozen, 10) {
				logx.Infof("jwt_blacklist 中存在该token")
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
		}

		next(w, r)
	}
}
