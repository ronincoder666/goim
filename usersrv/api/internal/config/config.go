// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package config

import (
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	rest.RestConf

	// 用户服务 RPC 客户端
	UserSrvRpc zrpc.RpcClientConf

	Upload struct {
		MaxFileSize  int64    `json:",default=5242880"` // 默认5MB
		AllowedTypes []string `json:",optional"`
		MaxMemory    int64    `json:",default=10485760"` // 10MB最大内存
	}
}
