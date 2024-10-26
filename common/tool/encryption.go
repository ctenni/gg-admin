package tool

import (
	"crypto/md5"
	"fmt"
	"github.com/zeromicro/go-zero/core/logx"
	"golang.org/x/crypto/bcrypt"
	"io"
)

/** 加密方式 **/

func Md5ByString(str string) string {
	m := md5.New()
	_, err := io.WriteString(m, str)
	if err != nil {
		logx.Error(err)
	}
	arr := m.Sum(nil)
	return fmt.Sprintf("%x", arr)
}

func Md5ByBytes(b []byte) string {
	return fmt.Sprintf("%x", md5.Sum(b))
}

// 加密密码
func BcryptGeneratePWD(rawPassword string) (hashedPassword string) {
	// 对密码进行加密
	hashedPasswordBytes, err := bcrypt.GenerateFromPassword([]byte(rawPassword), bcrypt.DefaultCost)
	if err != nil {
		fmt.Println("Error encrypting password:", err)
		return
	}
	hashedPassword = string(hashedPasswordBytes)
	return

}

// 验证密码
func BcryptMatchPWD(pwd, hashPwd string) (bl bool) {
	bl = false
	// 验证密码
	err := bcrypt.CompareHashAndPassword([]byte(hashPwd), []byte(pwd))
	if err != nil {
		bl = false
	} else {
		bl = true
	}
	return
}
