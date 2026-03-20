package logic

import (
	"context"

	"github.com/ronincoder666/goim/user/rpc/internal/svc"
	"github.com/ronincoder666/goim/user/rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserLogic {
	return &GetUserLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetUserLogic) GetUser(in *user.GetUserRequest) (*user.GetUserResponse, error) {
	return &user.GetUserResponse{
		Id:    1,
		Name:  "测试",
		Email: "sss",
	}, nil
}
