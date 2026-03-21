package config

import (
	"github.com/ronincoder666/goim/pkg/conf"
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	zrpc.RpcServerConf

	// mysql
	Mysql struct {
		DataSource string
	}

	// redis cluster configuration
	Cache cache.ClusterConf

	// 验证码长度
	// 验证码长度
	CaptchaLen int `json:",default=6"`
	// 手机号IP验证码限制
	CaptchaPhoneIpLimit []conf.Limit `json:",optional"`
	// 手机号验证码限制
	CaptchaPhoneAccountLimit []conf.Limit `json:",optional"`
	// 邮箱IP验证码限制
	CaptchaEmailIpLimit []conf.Limit `json:",optional"`
	// 邮箱验证码限制
	CaptchaEmailAccountLimit []conf.Limit `json:",optional"`
}

var DefaultIpLimit = []conf.Limit{
	// 5分钟内错误30次,封禁5分钟
	{Timeout: 5 * 60, TriggerTime: 30, ForbiddenTime: 5 * 60},
	// 1个小时内错误100次,封禁一天
	{Timeout: 60 * 60, TriggerTime: 100, ForbiddenTime: 60 * 60 * 24},
	// 5天内错误200次,封禁30天
	{Timeout: 60 * 60 * 24 * 5, TriggerTime: 200, ForbiddenTime: 60 * 60 * 24 * 30},
}

var DefaultAccountLimit = []conf.Limit{
	// 5分钟内错误3次,封禁5分钟
	{Timeout: 5 * 60, TriggerTime: 3, ForbiddenTime: 5 * 60},
	// 1个小时内错误10次,封禁一天
	{Timeout: 60 * 60, TriggerTime: 10, ForbiddenTime: 60 * 60 * 24},
	// 5天内错误20次,封禁30天
	{Timeout: 60 * 60 * 24 * 5, TriggerTime: 20, ForbiddenTime: 60 * 60 * 24 * 30},
}
