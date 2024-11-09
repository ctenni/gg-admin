package model

type SysUserMiniProgramInfo struct {
	OpenID     string `json:"openId"`
	SessionKey string `json:"sessionKey"`
	UnionID    string `json:"unionId"`
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
}
