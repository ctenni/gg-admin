package userauthservicelogic

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"gg-admin/common/errorx"
	"gg-admin/rpc/userAuth/internal/svc"
	"gg-admin/rpc/userAuth/pb/userAuthClient"
	"github.com/dchest/captcha"

	"github.com/zeromicro/go-zero/core/logx"
)

type CaptchaLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCaptchaLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CaptchaLogic {
	return &CaptchaLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取验证码
func (l *CaptchaLogic) Captcha(in *userAuthClient.CaptchaReq) (resp *userAuthClient.CaptchaResp, err error) {
	// 生成验证码 ID
	//captchaId := fmt.Sprintf("%v",time.Now().UnixMilli())
	resp = &userAuthClient.CaptchaResp{}
	captchaId := captcha.New()
	// 生成验证码值
	captchaVal := captcha.RandomDigits(6)
	captchaValStr := digitsToString(captchaVal)
	//验证码存入redis 缓存
	err = l.svcCtx.CustomRedis.Redis.SetexCtx(l.ctx, "gg-admin:login:captchaId:"+captchaId, captchaValStr, 60)
	if err != nil {
		logx.Error(err)
		err = errorx.LOGIN_CAPTCHA_C_ERROR
		return
	}

	//redisTool.SetString(captchaId,captchaValStr,time.Minute)
	logx.Info("captchaId ", captchaId, " captchaValStr ", captchaValStr)

	// 获取验证码图片
	//var img *captcha.Image
	img := captcha.NewImage(captchaId, captchaVal, captcha.StdWidth, captcha.StdHeight)

	// 将图片编码为 Base64
	var imgBuf bytes.Buffer
	img.WriteTo(&imgBuf)
	imgBase64Str := base64.StdEncoding.EncodeToString(imgBuf.Bytes())
	imgBase64Str = "data:image/png;base64," + imgBase64Str
	resp.CaptchaId = captchaId
	resp.OpenCaptcha = true
	resp.CenterLength = 6
	resp.PicPath = imgBase64Str
	return
}

func digitsToString(digits []byte) string {
	var result string
	for _, d := range digits {
		result += fmt.Sprintf("%d", d)
	}
	return result
}
