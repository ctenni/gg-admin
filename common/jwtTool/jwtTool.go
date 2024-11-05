package jwtTool

import (
	"encoding/json"
	"fmt"
	"github.com/golang-jwt/jwt/v4"
	"github.com/zeromicro/go-zero/core/logx"
)

// @secretKey: JWT 加解密密钥
// @iat: 时间戳
// @seconds: 过期时间，单位秒
// @payload: 数据载体
func GetJwtToken(secretKey string, iat, seconds int64, userJwtInfo *UserJwtInfo, customKey string, customVal any) (string, error) {
	claims := make(jwt.MapClaims)
	if seconds <= 0 {

		//claims["exp"] = 0
		//claims["iat"] = 0
	} else {
		claims["exp"] = iat + seconds
		claims["iat"] = iat
	}
	swjiBytes, err := json.Marshal(userJwtInfo)
	if err != nil {
		logx.Error(err)
		return "", err
	}
	claims["userJwtInfo"] = string(swjiBytes)
	//if len(customKey) > 0 {
	//	claims[customKey] = customVal
	//}
	token := jwt.New(jwt.SigningMethodHS256)
	token.Claims = claims
	return token.SignedString([]byte(secretKey))
}
func ExtractClaims(tokenStr string, secretKey string) (jwtmc *jwt.MapClaims, suji *UserJwtInfo, bl bool) {
	suji = new(UserJwtInfo)
	jwtmc = new(jwt.MapClaims)
	bl = false
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		return []byte(secretKey), nil
	})
	if err != nil {
		return
	}
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		if claims["userJwtInfo"] != nil {
			json.Unmarshal([]byte(fmt.Sprintf("%v", claims["userJwtInfo"])), suji)
			bl = true
		}
		*jwtmc = claims
		return
	}
	return
}

type UserJwtInfo struct {
	ID         int64  `json:"id"`
	Mobile     string `json:"mobile"`
	Status     int64  `json:"status"`
	RoleID     int64  `json:"roleId"`
	SysType    int64  `json:"sysType"`
	TenantID   int64  `json:"tenantId"`
	TenantName string `json:"tenantName"`
}
