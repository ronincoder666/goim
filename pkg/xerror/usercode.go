package xerror

// UserError 用户错误码
const UserError = 2101000

var (
	InvalidPhoneErr      = NewCodeError(UserError+1, "手机号不合法")
	CodeFastLimitedErr   = NewCodeError(UserError+2, "验证码发送太快了")
	CodePhoneErr         = NewCodeError(UserError+3, "手机验证码错误")
	CodeCaptchaErr       = NewCodeError(UserError+4, "图形验证码错误")
	CodeEmailErr         = NewCodeError(UserError+5, "邮箱验证码错误")
	DuplicateRegisterErr = NewCodeError(UserError+6, "重复注册")
	UnRegisterErr        = NewCodeError(UserError+7, "用户账号未注册")
	PasswordErr          = NewCodeError(UserError+8, "账号或密码错误")
	CaptchaErr           = NewCodeError(UserError+9, "验证码错误")
	NotLoginErr          = NewCodeError(UserError+10, "用户账号未登录")
	NotSupportLoginErr   = NewCodeError(UserError+11, "不支持的登录方式")
	AccountOrIpForbidden = NewCodeError(UserError+12, "账号被禁用")
	PasswordLevel        = NewCodeError(UserError+13, "密码强度不够")
	AccountKickedOutErr  = NewCodeError(UserError+14, "账号被顶出")
	AccountNotMatchErr   = NewCodeError(UserError+15, "账号不匹配")
)
