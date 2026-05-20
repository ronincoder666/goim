package conf

// RegType 注册方式
type RegType = string

// phone 手机号 email 邮箱
const (
	RegEmail RegType = "email" //邮箱
	RegPhone         = "phone" //手机号
)
