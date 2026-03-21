package conf

// Limit 配置文件
type Limit struct {
	Timeout       int // 超时时间:单位秒
	TriggerTime   int // 错误密码次数
	ForbiddenTime int //账号或 ip 冻结时间
}
