package conf

// Captcha 验证码类型
type Captcha = string

// CaptchaUse 验证码用途
const (
	CaptchaTypePhone = "phone" // 手机验证码
	CaptchaTypeImage = "image" //图形验证码
	CaptchaTypeEmail = "email" // 邮箱验证码
)

const (
	CaptchaUseRegister  = "register"  // 注册验证码
	CaptchaUseChangePwd = "changePwd" // 修改密码验证码
	CaptchaUseForgetPwd = "forgetPwd" // 忘记密码验证码
	CaptchaBindPhone    = "bindPhone" // 绑定手机号验证码
	CaptchaBindEmail    = "bindEmail" // 绑定邮箱验证码
)

// CaptchaExpire 验证码有效期
const (
	CaptchaExpire = 600 // 验证码有效期 10 分钟
)
