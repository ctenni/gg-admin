package wxTool

import (
	"context"
	"github.com/wechatpay-apiv3/wechatpay-go/core"
	"github.com/wechatpay-apiv3/wechatpay-go/core/auth/verifiers"
	"github.com/wechatpay-apiv3/wechatpay-go/core/downloader"
	"github.com/wechatpay-apiv3/wechatpay-go/core/notify"
	"github.com/wechatpay-apiv3/wechatpay-go/core/option"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments/jsapi"
	"github.com/wechatpay-apiv3/wechatpay-go/services/refunddomestic"
	"github.com/wechatpay-apiv3/wechatpay-go/services/transferbatch"
	"github.com/wechatpay-apiv3/wechatpay-go/utils"
	"github.com/zeromicro/go-zero/core/logc"
	"log"
)

/*
初始化jsapi支付相关接口客户端
1. 获取商户私钥
2. 初始化 client
3. 初始化jsapi api service
返回值：svc
*/
func JsapiInitWeChatPayJsapiApiService(ApiClientKeyPath, MchID, MchCertificateSerialNumber, MchAPIv3Key string) (svc *jsapi.JsapiApiService) {
	ctx := context.Background()

	// 使用 utils 提供的函数从本地文件中加载商户私钥，商户私钥会用来生成请求的签名
	mchPrivateKey, err := utils.LoadPrivateKeyWithPath(ApiClientKeyPath)
	if err != nil {
		logc.Errorf(ctx, "load merchant private key error:%s", err.Error())
		return
	}

	// 使用商户私钥等初始化 client，并使它具有自动定时获取微信支付平台证书的能力
	opts := []core.ClientOption{
		option.WithWechatPayAutoAuthCipher(MchID, MchCertificateSerialNumber, mchPrivateKey, MchAPIv3Key),
	}
	client, err := core.NewClient(ctx, opts...)
	if err != nil {
		logc.Errorf(ctx, "平台证书下载管理器 err:%s", err.Error())
		return
	}

	svc = &jsapi.JsapiApiService{Client: client}

	// 发送请求，以下载微信支付平台证书为例
	// https://pay.weixin.qq.com/wiki/doc/apiv3/wechatpay/wechatpay5_1.shtml
	//svc := certificates.CertificatesApiService{Client: client}
	//resp, result, err := svc.DownloadCertificates(ctx)
	//logc.Infof(ctx, "resp:%+v, result:%+v, err:%v", resp, result, err)

	return
}

/*
初始化支付回调通知处理handler
1. 获取商户私钥
2. 初始化 client
3. 初始化handler
返回值：handler
*/
func JsapiInitWeChatPayJsapiApiNotifyHandler(ApiClientKeyPath, MchID, MchCertificateSerialNumber, MchAPIv3Key string) (handler *notify.Handler) {

	ctx := context.Background()
	// 使用 utils 提供的函数从本地文件中加载商户私钥，商户私钥会用来生成请求的签名
	mchPrivateKey, err := utils.LoadPrivateKeyWithPath(ApiClientKeyPath)
	if err != nil {
		log.Fatal("load merchant private key error")
	}
	// 1. 使用 `RegisterDownloaderWithPrivateKey` 注册下载器
	err = downloader.MgrInstance().RegisterDownloaderWithPrivateKey(ctx, mchPrivateKey, MchCertificateSerialNumber, MchID, MchAPIv3Key)
	// 2. 获取商户号对应的微信支付平台证书访问器
	certificateVisitor := downloader.MgrInstance().GetCertificateVisitor(MchID)
	// 3. 使用证书访问器初始化 `notify.Handler`
	handler, err = notify.NewRSANotifyHandler(MchAPIv3Key, verifiers.NewSHA256WithRSAVerifier(certificateVisitor))
	if err != nil {
		logc.Errorf(context.Background(), "JsapiInitWeChatPayJsapiApiNotifyHandler err:%v", err)
		logc.Must(err)
		return nil
	}

	return
}

/*
初始化企业付款到零钱接口客户端
1. 获取商户私钥
2. 初始化 client
3. 初始化transferbatch api service
返回值：svc
*/
func JsapiInitWeChatTransferBatchApiService(ApiClientKeyPath, MchID, MchCertificateSerialNumber, MchAPIv3Key string) (svc *transferbatch.TransferBatchApiService) {
	ctx := context.Background()

	// 使用 utils 提供的函数从本地文件中加载商户私钥，商户私钥会用来生成请求的签名
	mchPrivateKey, err := utils.LoadPrivateKeyWithPath(ApiClientKeyPath)
	if err != nil {
		logc.Errorf(ctx, "load merchant private key error:%s", err.Error())
		return
	}

	// 使用商户私钥等初始化 client，并使它具有自动定时获取微信支付平台证书的能力
	opts := []core.ClientOption{
		option.WithWechatPayAutoAuthCipher(MchID, MchCertificateSerialNumber, mchPrivateKey, MchAPIv3Key),
	}
	client, err := core.NewClient(ctx, opts...)
	if err != nil {
		logc.Errorf(ctx, "平台证书下载管理器 err:%s", err.Error())
		return
	}
	svc = &transferbatch.TransferBatchApiService{Client: client}

	// 发送请求，以下载微信支付平台证书为例
	// https://pay.weixin.qq.com/wiki/doc/apiv3/wechatpay/wechatpay5_1.shtml
	//svc := certificates.CertificatesApiService{Client: client}
	//resp, result, err := svc.DownloadCertificates(ctx)
	//logc.Infof(ctx, "resp:%+v, result:%+v, err:%v", resp, result, err)

	return
}

/*
初始化退款接口客户端
1. 获取商户私钥
2. 初始化 client
3. 初始化refunddomestic api service
返回值：svc
*/
func JsapiInitRefundsApiService(ApiClientKeyPath, MchID, MchCertificateSerialNumber, MchAPIv3Key string) (svc *refunddomestic.RefundsApiService) {
	ctx := context.Background()

	// 使用 utils 提供的函数从本地文件中加载商户私钥，商户私钥会用来生成请求的签名
	mchPrivateKey, err := utils.LoadPrivateKeyWithPath(ApiClientKeyPath)
	if err != nil {
		logc.Errorf(ctx, "load merchant private key error:%s", err.Error())
		return
	}

	// 使用商户私钥等初始化 client，并使它具有自动定时获取微信支付平台证书的能力
	opts := []core.ClientOption{
		option.WithWechatPayAutoAuthCipher(MchID, MchCertificateSerialNumber, mchPrivateKey, MchAPIv3Key),
	}
	client, err := core.NewClient(ctx, opts...)
	if err != nil {
		logc.Errorf(ctx, "平台证书下载管理器 err:%s", err.Error())
		return
	}

	svc = &refunddomestic.RefundsApiService{Client: client}

	// 发送请求，以下载微信支付平台证书为例
	// https://pay.weixin.qq.com/wiki/doc/apiv3/wechatpay/wechatpay5_1.shtml
	//svc := certificates.CertificatesApiService{Client: client}
	//resp, result, err := svc.DownloadCertificates(ctx)
	//logc.Infof(ctx, "resp:%+v, result:%+v, err:%v", resp, result, err)

	return
}
