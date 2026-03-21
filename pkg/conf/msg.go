package conf

type NotifyCode = string

// 通知验证码
const (
	NotifyCodeUserRegisterCaptcha  NotifyCode = "userRegisterCaptcha"
	NotifyCodeUserChangePwdCaptcha NotifyCode = "userChangePwdCaptcha"
)

type NotifyType = string

// 通知类型
const (
	NotifyTypeSms   NotifyType = "sms"   //短信
	NotifyTypeEmail NotifyType = "email" //邮箱
)

type AccountType = string

const (
	AccountTypePhone = "phone"
	AccountTypeEmail = "email"
)
