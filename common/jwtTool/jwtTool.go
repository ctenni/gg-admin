package jwtTool

import (
	"encoding/json"
	"fmt"
	"gg-admin/common/errorx"
	"github.com/golang-jwt/jwt/v4"
	"github.com/zeromicro/go-zero/core/logx"
)

// @secretKey: JWT 加解密密钥
// @iat: 时间戳
// @seconds: 过期时间，单位秒
// @payload: 数据载体
func GetJwtToken(secretKey, issuer string, iat, seconds int64, userJwtInfo *UserJwtInfo) (string, error) {
	claims := make(jwt.MapClaims)
	if seconds <= 0 {
		seconds = 86400
		//claims["exp"] = 0
		//claims["iat"] = 0
	}
	claims["exp"] = iat + seconds
	claims["iat"] = iat
	claims["iss"] = issuer

	userJwtInfoBytes, err := json.Marshal(userJwtInfo)
	if err != nil {
		logx.Error(err)
		return "", err
	}
	claims["userJwtInfo"] = string(userJwtInfoBytes)

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secretKey))
}
func ExtractClaims(tokenStr, secretKey, issuer string) (jwtmc *jwt.MapClaims, userJwtInfo *UserJwtInfo, err error) {
	userJwtInfo = new(UserJwtInfo)
	jwtmc = new(jwt.MapClaims)
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		return []byte(secretKey), nil
	})
	if err != nil {
		err = errorx.USER_TOKEN_PARSE_ERROR
		return
	}
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		if claims["iss"] != issuer {
			logx.Errorf("jwt解析异常：jwt中iss：%v与系统Issuer不一致：%v", claims["iss"], issuer)
			err = errorx.USER_TOKEN_ISSUER_ERROR
			return
		}
		if claims["userJwtInfo"] != nil {
			json.Unmarshal([]byte(fmt.Sprintf("%v", claims["userJwtInfo"])), userJwtInfo)
		}
		*jwtmc = claims
		return
	}
	return
}

type UserJwtInfo struct {
	TokenID    int64  `json:"tokenId"`
	ID         int64  `json:"id"`
	Mobile     string `json:"mobile"`
	Nickname   string `json:"nickname"`
	Avatar     string `json:"avatar"`
	Status     int64  `json:"status"`
	RoleID     int64  `json:"roleId"`
	SysType    int64  `json:"sysType"`
	TenantID   int64  `json:"tenantId"`
	TenantName string `json:"tenantName"`
}
