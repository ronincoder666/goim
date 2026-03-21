package logic

import (
	"context"

	"github.com/ronincoder666/goim/usersrv/rpc/internal/svc"
	"github.com/ronincoder666/goim/usersrv/rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserSettingsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUserSettingsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserSettingsLogic {
	return &UserSettingsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 用户设置
func (l *UserSettingsLogic) UserSettings(in *user.UserSettingsReq) (*user.Empty, error) {
	// todo: add your logic here and delete this line

	return &user.Empty{}, nil
}
