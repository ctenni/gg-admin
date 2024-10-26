package verifyTool

import "regexp"

/*
校验字符串长度
str len eql
*/
func LenEql(str string, l int) bool {
	if str == "" {
		return false
	}
	strLen := len([]rune(str))
	return l == strLen
}

/*
校验字符串长度范围
*/
func LenRange(str string, min int, max int) bool {
	if str == "" {
		return false
	}
	strLen := len([]rune(str))
	return strLen >= min && strLen <= max
}

// 身份证号验证正则表达式
// 18位身份证 ^(\d{17})([0-9]|X)$
// (^\d{15}$) 15位身份证
// (^\d{18}$) 18位身份证
// (^\d{17}(\d|X|x)$) 18位身份证 最后一位为X的用户
var idCardRegexp = regexp.MustCompile(`^(\d{15}$|^\d{18}$|^\d{17}(\d|X|x))$`)

// 手机号验证正则表达式
var phoneRegexp = regexp.MustCompile(`^1[3-9]\d{9}$`)

/*
正则表达式
校验手机号
*/
func CheckPhone(phone string) bool {
	return phoneRegexp.MatchString(phone)
}

/*
校验身份证号
*/
func CheckIDCard(idCard string) bool {
	return idCardRegexp.MatchString(idCard)
}
