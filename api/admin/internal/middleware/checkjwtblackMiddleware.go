package middleware

import (
	"encoding/json"
	"fmt"
	"gg-admin/common/jwtTool"
	"gg-admin/common/tool/encryptTool"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"net/http"
)

type CheckJwtBlackMiddleware struct {
	redisClient *redis.Redis
}

func NewCheckJwtBlackMiddleware(redisClient *redis.Redis) *CheckJwtBlackMiddleware {
	return &CheckJwtBlackMiddleware{
		redisClient: redisClient,
	}
}

func (m *CheckJwtBlackMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")
		logx.Debugf("token:%v", token)
		userJwtInfoStr := r.Context().Value("userJwtInfo")
		userJwtInfo := &jwtTool.UserJwtInfo{}
		err := json.Unmarshal([]byte(fmt.Sprintf("%s", userJwtInfoStr)), userJwtInfo)
		if err != nil {
			logx.Error(r.Context(), "从请求体的上下文中获取 userJwtInfo 失败 ", err.Error())
		} else {
			logx.Debugf("从请求体的上下文中获取 userJwtInfo 成功 %+v", userJwtInfo)
			redisKey := "gg-admin:login:jwtBlackList:" + encryptTool.SHA256HashSum256String(token)
			redisStr, err1 := m.redisClient.Get(redisKey)
			if err1 != nil {
				logx.Error(r.Context(), "从 redis 中获取 jwt_blacklist 失败 ", err1.Error())
			} else {
				logx.Debugf("从 redis 中获取 jwt_blacklist 成功 key:%v,val:%+v", redisKey, redisStr)
				if redisStr == "invalid" {
					logx.Infof("jwt_blacklist 中存在该token")
					w.WriteHeader(http.StatusUnauthorized)
					return
				}
			}
		}
		next(w, r)
	}
}
