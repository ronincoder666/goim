// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"github.com/ronincoder666/goim/user/rpc/user"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/ronincoder666/goim/user/api/internal/svc"
	"github.com/ronincoder666/goim/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateUserLogic {
	return &CreateUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateUserLogic) CreateUser(req *types.CreateUserReq) (resp *types.CreateUserResp, err error) {
	if req.Phone == "" {
		return nil, status.Error(codes.InvalidArgument, "手机号不能为空")
	}
	if req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "密码不能为空")
	}
	createUserResp, err := l.svcCtx.User.CreateUser(l.ctx, &user.CreateUserReq{
		Name:     req.Name,
		Phone:    req.Phone,
		Nikename: req.Nikename,
		Password: req.Password,
		Gender:   req.Gender,
	})
	if err != nil {
		return nil, err
	}
	return &types.CreateUserResp{Id: createUserResp.Id}, nil
}
