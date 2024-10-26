package encryptTool

import (
	"encoding/base64"
	"fmt"
	"testing"
)

func Test_aes_test(t *testing.T) {
	var aeskey = []byte("#$EDRF%tgfr4&*()") //16位
	//var aeskey = []byte("GHJhyt67^&%*UJhgTRFGTHYU") //24位
	//var aeskey = []byte("GHJhyt67^&%gfr4&*()*UJhgTRFGTHYU") //32位
	pass := []byte("{rdStr1='B=_7Q6l]cpe;nTU[42PfN.97YsA,E73_*UNM7FPt7wqOkO;bMR$V-w2;f', permissionid=[1, 2, 3, 4, 5], authProductID='08CC2DF644CE421D57CC2084AAEB0184', authProductSN='175E7B21BFA950C008FEFE18C873CAE6', authProductName='camas', authType=1, authTerm='20241231', isDisplayBetaAuthInfo=0, betaAuthTerm='00000000', authUserName='河南灵创电子科技有限公司', functionModule=2, authQuantity=0, authIssueDate='20240101', authArea='河南省郑州市金水区', ext1='ext1', ext2='ext2', sysUpgradeTerm='20241231', threatIntelligenceUpgradeTerm='20241231', fingerprintUpgradeTerm='20241231', lcpocZeroUpgradeTerm='20241231', lcpocFirstUpgradeTerm='20241231', rdStr2='+AXSU-zh^Fd;H2mv%y<5DpvVo|,7Hez;r^Ko0%LcjF[2K2MiT@_q3*jinWloDuFqA1|o-Eq8qQbeopka];Rk#;HMqPx%Vv'}")
	aesEnDnTest(pass, aeskey)
}

/*
测试加解密函数
*/
func aesEnDnTest(pass []byte, aeskey []byte) {
	xpass, err := aesEncrypt(pass, aeskey)
	if err != nil {
		fmt.Println(err)
		return
	}
	//fmt.Printf("加密后:%s\n", string(xpass))

	pass64 := base64.StdEncoding.EncodeToString(xpass)
	fmt.Printf("base64加密后:%v\n", pass64)

	bytesPass, err := base64.StdEncoding.DecodeString(pass64)
	if err != nil {
		fmt.Println("1-", err)
		return
	}
	fmt.Printf("base64解密后:xpass%v\n", bytesPass)

	tpass, err := aesDecrypt(bytesPass, aeskey)
	if err != nil {
		fmt.Println("2-", err)
		return
	}
	fmt.Printf("解密后:%s\n", tpass)
}
