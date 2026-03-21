package logic

import (
	"context"

	"github.com/ronincoder666/goim/usersrv/rpc/internal/svc"
	"github.com/ronincoder666/goim/usersrv/rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserCheckTokenLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUserCheckTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserCheckTokenLogic {
	return &UserCheckTokenLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 检测 token
func (l *UserCheckTokenLogic) UserCheckToken(in *user.UserCheckTokenReq) (*user.UserCheckTokenResp, error) {
	// todo: add your logic here and delete this line

	return &user.UserCheckTokenResp{}, nil
}
