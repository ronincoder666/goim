// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package auth

import (
	"context"

	"github.com/ronincoder666/goim/usersrv/api/internal/svc"
	"github.com/ronincoder666/goim/usersrv/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserChangePwdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserChangePwdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserChangePwdLogic {
	return &UserChangePwdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UserChangePwdLogic) UserChangePwd(req *types.UserChangePwdReq) (resp *types.BaseResp, err error) {
	// todo: add your logic here and delete this line

	return
}
