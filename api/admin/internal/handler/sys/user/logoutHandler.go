package user

import (
	"gg-admin/common/jwtTool"
	"gg-admin/common/result"
	"gg-admin/rpc/authHub/model"
	"github.com/zeromicro/go-zero/core/logx"
	"net/http"
	"strconv"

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
		jwtmc, jwtInfo, bl := jwtTool.ExtractClaims(tokenStr, svcCtx.Config.JwtAuth.AccessSecret, svcCtx.Config.JwtAuth.Issuer)
		logx.Infof("jwtmc:%+v,jwtInfo:%+v,bl:%v", jwtmc, jwtInfo, bl)
		//设置黑名单的到期时间也为此事件，是黑名单不存在了，此token也过期了
		redisKey := "gg-admin:login:jwtBlackList:" + strconv.FormatInt(jwtInfo.TokenID, 10)
		err := svcCtx.CustomRedis.Redis.Setex(redisKey, strconv.FormatInt(model.SysUserTokenStatusFrozen, 10), svcCtx.Config.JwtAuth.AccessExpire)

		var resp types.LogoutResp
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			responseSuccessBean := result.Success(resp)
			httpx.OkJsonCtx(r.Context(), w, responseSuccessBean)
		}
	}
}
