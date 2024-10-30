package user

import (
	"gg-admin/common/jwtTool"
	"gg-admin/common/result"
	"gg-admin/common/tool/encryptTool"
	"github.com/zeromicro/go-zero/core/logx"
	"net/http"

	"gg-admin/api/admin/internal/logic/sys/user"
	"gg-admin/api/admin/internal/svc"
	"gg-admin/api/admin/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 退出登录
func LogoutHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tokenStr := r.Header.Get("Authorization")
		logx.Info(r.Context(), "tokenStr: ", tokenStr)
		//获取token的到期时间
		jwtmc, jwtInfo, bl := jwtTool.ExtractClaims(tokenStr, svcCtx.Config.Auth.AccessSecret)
		logx.Infof("jwtmc:%+v,jwtInfo:%+v,bl:%v", jwtmc, jwtInfo, bl)
		//设置黑名单的到期时间也为此事件，是黑名单不存在了，此token也过期了
		redisKey := "gg-admin:login:jwt_blacklist:" + encryptTool.SHA256HashSum256String(tokenStr)
		svcCtx.CustomRedis.Redis.Setex(redisKey, "invalid", svcCtx.Config.Auth.AccessExpire)

		var req types.LogoutReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := user.NewLogoutLogic(r.Context(), svcCtx)
		resp, err := l.Logout(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			responseSuccessBean := result.Success(resp)
			httpx.OkJsonCtx(r.Context(), w, responseSuccessBean)
		}
	}
}
