package errorx

import "fmt"

const OK_CODE int = 200

/**(服务 功能 类别  3 3 3 为组成**/

var (

	//========================================通用 100========================================

	SERVER_OK                 = NewCustomError(OK_CODE, "success")
	SERVER_COMMON_ERROR       = NewCustomError(100001001, "系统基础异常，请联系管理员！")
	SERVER_SERVICE_RPC__ERROR = NewCustomError(100001002, "系统服务间通讯异常！")
	NACOS_REGISTER_ERROR      = NewCustomError(100000002, "nacos注册失败")

	//========================================数据库及缓存101========================================

	//==========db 101001

	DB_ERROR                 = NewCustomError(101001001, "数据库繁忙,请稍后再试")
	DB_OPERATE_C_ERROR       = NewCustomError(101001002, "数据操作异常c")
	DB_OPERATE_R_ERROR       = NewCustomError(101001003, "查询数据异常r")
	DB_OPERATE_U_ERROR       = NewCustomError(101001004, "数据操作异常u")
	DB_OPERATE_D_ERROR       = NewCustomError(101001005, "数据操作异常d")
	DB_DUPLICATE_ENTRY_ERROR = NewCustomError(101001006, "字段唯一性校验，值重复")
	DB_DATA_NOT_EXIST_ERROR  = NewCustomError(101001007, "数据不存在")
	//redis 101002
	REDIS_LINK_DATA_ERROR = NewCustomError(101002001, "redis连接失败")
	REDIS_SET_DATA_ERROR  = NewCustomError(101002002, "redis写入数据失败")
	REDIS_GET_DATA_ERROR  = NewCustomError(101002003, "redis读取数据失败")
	//数据类型与业务逻辑不匹配
	REDIS_DATA_TYPE_NOT_MATCH_ERROR     = NewCustomError(101002004, "redis数据类型与业务逻辑不匹配")
	REDIS_CTL_IP_REQUEST_TOO_FREQUENTLY = NewCustomError(101002005, "请求过于频繁，请稍后再试")
	//biZ
	BIZ_UPLOAD_FILE_URL_HTTP_START_ERROR = NewCustomError(101001008, "文件url格式，要以http/https开头!")

	//========================================sys服务 102========================================

	//==========tenant 租户102001 ==========

	TENANT_NOT_EXIST_ERROR = NewCustomError(102001001, "租户不存在")
	TENANT_NOT_AUTH_ERROR  = NewCustomError(102001002, "租户未授权")
	//租户下存在角色
	TENANT_HAS_ROLE_ERROR = NewCustomError(102001003, "该租户下存在角色，请先删除角色")

	//==========菜单管理 102002 ==========

	//==========API管理 102003 ==========

	API_PARENT_NAME_EXIST = NewCustomError(102003001, "父级菜单名称已存在")

	//==========登录 102004==========

	LOGIN_USERNAME_PASSWORD_ERROR               = NewCustomError(102004001, "账号密码错误")
	LOGIN_CAPTCHA_NO_EXIST_ERROR                = NewCustomError(102004002, "验证码不存在")
	LOGIN_CAPTCHA_C_ERROR                       = NewCustomError(102004003, "验证码生成失败")
	LOGIN_CAPTCHA_ERROR                         = NewCustomError(102004004, "验证码错误")
	LOGIN_JWT_CREATE_ERROR                      = NewCustomError(102004005, "token生成失败")
	LOGIN_MINIPROGRAM_HTTP_REQUEST_ERROR        = NewCustomError(102004006, "登录-调用小程序接口异常")
	LOGIN_MINIPROGRAM_CODE_GET_SESSION_ERROR    = NewCustomError(102004007, "用户code获取用户session异常")
	LOGIN_MINIPROGRAM_HTTP_RESPSONE_PARSE_ERROR = NewCustomError(102004008, "登录-调用小程序接口,相应数据解析异常")
	LOGIN_USER_STATUS_FROZEN_ERROR              = NewCustomError(102004009, "用户状态冻结")
	LOGIN_USER_ROLE_NOT_EXIST_ERROR             = NewCustomError(102004010, "用户未分配角色！")

	//==========注册 102005==========

	REGISTER_MOBILE_EXIST      = NewCustomError(102005001, "手机号账号已存在")
	REGISTER_USER_LOCK_ERROR   = NewCustomError(102005002, "注册功能锁定，稍后尝试！")
	REGISTER_USER_UNLOCK_ERROR = NewCustomError(102005003, "注册功能，释放redis锁，失败！")

	//用户角色菜单权限认证、授权 urmp 102006
	//==========user 102006==========

	USER_TOKEN_PARSE_ERROR            = NewCustomError(102006001, "token解析失败")
	USER_TOKEN_ISSUER_ERROR           = NewCustomError(102006002, "token签发者错误，请重新登陆")
	USER_USER_HAVE_NO_AUTH            = NewCustomError(102006003, "用户没有权限访问该资源")
	USER_USER_HAVE_NO_ANY_AUTH        = NewCustomError(102006004, "用户还没有分配角色或者还没有分配角色权限d")
	USER_OLD_PASSWORD_NOT_MATCH_ERROR = NewCustomError(102006005, "旧密码不正确")
	USER_PASSWORD_ENCRYPT_ERROR       = NewCustomError(102006006, "密码加密失败")

	//==========role102007==========

	ROLE_NOT_EXIST_ERROR                 = NewCustomError(102007001, "角色不存在")
	ROLE_AUTH_NO_ERROR                   = NewCustomError(102007002, "角色没有权限")
	ROLE_MORE_THAN_ONE_ERROR             = NewCustomError(102007003, "角色超过1个!")
	ROLE_HAS_USER_NOT_ALLOW_DELETE_ERROR = NewCustomError(102007004, "该角色下存在用户，不允许删除")

	//==========menu 102008==========

	//==========permission 102009==========

	CASBIN_RBAC_CHECK_API_AUTH_ERROR = NewCustomError(102009001, "RBAC 权限认证失败!")

	//==========用户 信息 租户 102010==========

	TENANT_ID_NOT_EXIST_ERROR   = NewCustomError(102010001, "租户信息不存在")
	TENANT_DATA_NO_AUTH_ERROR   = NewCustomError(102010003, "数据没有权限")
	USER_TENANT_NOT_EXIST_ERROR = NewCustomError(102010002, "你的租户休息不存在")
	USER_INFO_NOT_EXIST_ERROR   = NewCustomError(102010004, "用户Info信息不存在")

	//========================================payment 服务 103========================================
	//==========预支付 103001==========

	PAYMENT_PREPAY_ERROR                                        = NewCustomError(103001001, "预支付异常")
	PAYMENT_PREPAY_TYPE_ERROR                                   = NewCustomError(103001002, "预支付类型错误！")
	PAYMENT_PREPAY_AMOUNT_WRONG_ERROR                           = NewCustomError(103001003, "预支付-金额错误！")
	PAYMENT_PREPAY_TOTAL_EXCEED_SINGLE_TRANSACTION_LIMIT__ERROR = NewCustomError(103001004, "预支付-金额大于单笔最大限额！")
	PAYMENT_PREPAY_AMOUNT_CONVERT_WRONG_ERROR                   = NewCustomError(103001005, "预支付-金额转换错误！")

	//==========支付回调通知--小程序 103002

	PAYMENT_NOTIFY_WXLITE_PARSE_NOTIFY_REQUEST_ERROR              = NewCustomError(103002001, "微信支付回调,验签未通过，或者解密异常")
	PAYMENT_NOTIFY_WXLITE_GET_PAYORDER_BY_PAY_ORDER_ID_ERROR      = NewCustomError(103002002, "微信支付回调,根据商家内部订单号pay_order_id查询支付订单数据异常")
	PAYMENT_NOTIFY_WXLITE_PAY_AMOUNT_NOT_EQUAL_ORDER_AMOUNT_ERROR = NewCustomError(103002003, "微信支付回调,用户支付金额与支付订单金额不一致")
	PAYMENT_NOTIFY_WXLITE_TRADE_STATE_ERROR                       = NewCustomError(103002004, "微信支付回调,微信返回支付状态异常")
	PAYMENT_NOTIFY_WXLITE_UPDATE_PAYORDER_STATUS_ERROR            = NewCustomError(103002005, "微信支付回调,更新支付订单状态异常")
	PAYMENT_NOTIFY_WXLITE_UPDATE_PAYORDER_IDS_ERROR               = NewCustomError(103002006, "微信支付回调,支付订单ids信息异常")
	PAYMENT_NOTIFY_WXLITE_ORDER_TYPE_NOT_EXIST_ERROR              = NewCustomError(103002007, "微信支付回调,支付订单支付类型未知/不存在")
	PAYMENT_NOTIFY_WXLITE_PAYNOTIFY_2_MQ_JSON_MARSHAL_ERROR       = NewCustomError(103002008, "微信支付回调,发送消息到队列,序列化异常")

	//==========退款==========103003

	PAYMENT_REFUND_ORDER_NOT_EXIST_ERROR = NewCustomError(103003001, "退款订单不存在")
	PAYMENT_REFUND_GET_PAY_ORDER_R_ERROR = NewCustomError(103003002, "获取支付订单数据异常！")
	//插入退款订单失败
	PAYMENT_REFUND_ORDER_C_ERROR          = NewCustomError(103003003, "插入退款订单异常！")
	PAYMENT_REFUND_WXPAY_API_REFUND_ERROR = NewCustomError(103003004, "微信退款api异常！")

	//==========退款 回调==========103004

	//========================================帖子108========================================

	POST_REMARK_PARENT_ID_NOT_EXIST_ERROR           = NewCustomError(108001001, "回复的评论id不存在")
	POST_TOPUP_PRICE_NOT_MATCH_ERROR                = NewCustomError(108001002, "置顶金额与配置金额不匹配")
	POST_TOPUP_PRICE_POST_REVIEW_PAYING             = NewCustomError(108001003, "置顶订单正在支付中，请勿重复置顶")
	POST_TOPUP_PRICE_POST_REVIEW_PAY_SUCCESS        = NewCustomError(108001004, "置顶订单支付成功，请等待管理员审核")
	POST_TOPUP_PRICE_POST_REVIEW_REFUND_AND_REFUNDS = NewCustomError(108001005, "置顶订单,审核不通过，退款中，请勿重复操作")

	//========================================跑腿109========================================

	//==========跑腿 109001

	ERRAND_DELETE_STATUS_CANNOT_CANCEL_ERROR                            = NewCustomError(109001001, "该订单状态不允许取消。") //已发起/待支付、支付超时、取消支付、订单取消《可以取消》
	ERRAND_PREPAY_ORDER_NOT_EXISTS_ERROR                                = NewCustomError(109001002, "跑腿-预支付，部分订单不存在！无法付款！")
	ERRAND_PREPAY_STATUS_NOT_SAME_ERROR                                 = NewCustomError(109001003, "跑腿-预支付，所有订单状态不一致！无法付款！")
	ERRAND_PREPAY_STATUS_CANNOT_ERROR                                   = NewCustomError(109001004, "该订单状态不允许支付！")                            //仅已发起/待支付、支付超时、取消支付《可以支付》
	ERRAND_UPDATE_STATUS_NO_AUTH_ERROR                                  = NewCustomError(109001005, "该订单状态，你无权修改！")                           //仅已发起/待支付、支付超时、取消支付《可以支付》
	ERRAND_PAYNOTIFY_UPDATE_STATUS_PAYORDERID_ALL_STATUS_NOT_SAME_ERROR = NewCustomError(109001006, "支付回调通知，同一支付订单下的所有跑腿订单状态不一致！")            //仅已发起/待支付、支付超时、取消支付《可以支付》
	ERRAND_PAYNOTIFY_UPDATE_STATUS_ORDERIDS_CONVAET_INT64_ERROR         = NewCustomError(109001007, "支付回调通知，修改跑腿订单状态，将订单中的id字符串转换为int64，异常！") //仅已发起/待支付、支付超时、取消支付《可以支付》

	//==========跑腿认证 109002

	ERRAND_AUTH_STATUS_NO_AUTH_ERROR = NewCustomError(109002001, "该认证状态，你无权操作！")

	//========================================钱包 110========================================

	//==========提现 110001
	WITHDRAW_STATUS_NO_AUTH_ERROR     = NewCustomError(110001001, "该提现状态，你无权操作！")
	WITHDRAW_AMOUNT_WRONG_ERROR       = NewCustomError(110001002, "提现金额错误！")
	WITHDRAW_BALANCE_NOT_ENOUGH_ERROR = NewCustomError(110001003, "余额不足，无法提现！")
	WITHDRAW_UPDATE_BALANCE_ERROR     = NewCustomError(110001004, "提现申请，更新余额和冻结金额异常！")
	//添加提现记录失败
	WITHDRAW_ADD_RECORD_ERROR           = NewCustomError(110001005, "添加提现记录异常！")
	WITHDRAW_STATUS_NOT_SAME_ERROR      = NewCustomError(110001006, "提现申请状态不一致,存在不是审核中的数据，无法审核!")
	WITHDRAW_TYPE_NOT_SAME_ERROR        = NewCustomError(110001007, "提现申请类型不一致，无法审核!")
	WITHDRAW_USER_NAME_NOT_EMPTY_ERROR  = NewCustomError(110001008, "提现申请,提现申请明细转账金额 >= 2,000元时，该笔明细必须填写收款用户姓名！")
	WITHDRAW_USER_NAME_NOT_ALLOW_ERROR  = NewCustomError(110001009, "提现申请,提现申请明细转账金额 < 0.3元时，不允许填写收款用户姓名！")
	WITHDRAW_AMOUNT_CONVERT_FEN_ERROR   = NewCustomError(110001010, "提现申请,金额转换位分异常！")
	WITHDRAW_CALL_PAYMENT_SERVICE_ERROR = NewCustomError(110001011, "提现申请-审核通过,调用payment服务异常！")
	WITHDRAW_APPLY_DATA_NOT_EXIST_ERROR = NewCustomError(110001012, "提现申请,根据ids查询所有的提现申请为空或记录数不一致!")

	//==========微信回调 110002
	//微信-商家转账批次单--回调,微信转账数量与转账金额与本地转账数量总金额不一致
	WX_TRANSFER_COMMON_ERROR                          = NewCustomError(110002001, "微信-商家转账批次单--回调，异常！")
	WX_TRANSFER_BATCH_CALLBACK_AMOUNT_NOT_EQUAL_ERROR = NewCustomError(110002002, "微信-商家转账批次单--回调,微信转账数量与转账金额与本地转账数量总金额不一致")
)

type CustomError struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

func NewCustomError(code int, msg string) *CustomError {
	return &CustomError{
		code, msg,
	}
}
func (receiver *CustomError) Error() string {
	return fmt.Sprintf("ErrCode:%v ErrMsg:%v", receiver.Code, receiver.Msg)
}

func (receiver *CustomError) ErrResp() CustomError {
	return CustomError{
		receiver.Code,
		receiver.Msg,
	}
}
