package encryptTool

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"github.com/zeromicro/go-zero/core/logx"
)

func PKCS5Padding(ciphertext []byte, blockSize int) []byte {
	padding := blockSize - len(ciphertext)%blockSize
	padtext := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(ciphertext, padtext...)
}

func PKCS5UnPadding(origData []byte) []byte {
	length := len(origData)
	unpadding := int(origData[length-1])
	return origData[:(length - unpadding)]
}

func aesEncrypt(origData, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	blockSize := block.BlockSize()
	origData = PKCS5Padding(origData, blockSize)
	blockMode := cipher.NewCBCEncrypter(block, key[:blockSize])
	crypted := make([]byte, len(origData))
	blockMode.CryptBlocks(crypted, origData)
	return crypted, nil
}

func aesDecrypt(crypted, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	blockSize := block.BlockSize()
	blockMode := cipher.NewCBCDecrypter(block, key[:blockSize])
	origData := make([]byte, len(crypted))
	blockMode.CryptBlocks(origData, crypted)
	origData = PKCS5UnPadding(origData)
	return origData, nil
}

func AesBase64Encrypt(pass []byte, aeskey []byte) (encryptStr string, err error) {
	xpass, err := aesEncrypt(pass, aeskey)
	if err != nil {
		logx.Errorf("加密失败:ERR:%v", err)
		return
	}
	//logx.Debugf( "AesBase64Encrypt aesEncrypt加密后:%s", string(xpass))
	encryptStr = base64.StdEncoding.EncodeToString(xpass)
	//logx.Debugf( "AesBase64Encrypt base64加密后:%s", encryptStr)
	return
}
func AesBase64Decrypt(encryptStr string, aeskey []byte) (dencryptStr string, err error) {
	bytesPass, err := base64.StdEncoding.DecodeString(encryptStr)
	if err != nil {
		logx.Errorf("解密失败:ERR:%v", err)
		return
	}
	//logx.Debugf( "AesBase64Encrypt base64解密后:%s", string(bytesPass))
	dencryptStrData, err := aesDecrypt(bytesPass, aeskey)
	if err != nil {
		logx.Errorf("解密失败:ERR:%v", err)
		return
	}
	//logx.Debugf( "AesBase64Encrypt aesEncrypt 解密后:%s", string(dencryptStrData))
	dencryptStr = string(dencryptStrData)
	return
}
