// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package svc

import (
	"github.com/ronincoder666/goim/usersrv/api/internal/config"
	"github.com/ronincoder666/goim/usersrv/api/internal/middleware"
	"github.com/ronincoder666/goim/usersrv/rpc/usermanage"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config               config.Config
	CheckTokenMiddleware rest.Middleware
	usermanage.UserManage
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:               c,
		CheckTokenMiddleware: middleware.NewCheckTokenMiddleware().Handle,
		UserManage:           usermanage.NewUserManage(zrpc.MustNewClient(c.UserSrvRpc)),
	}
}
