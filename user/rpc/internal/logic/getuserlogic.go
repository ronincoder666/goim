package logic

import (
	"context"
	"errors"
	"github.com/ronincoder666/goim/user/models"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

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

func (l *GetUserLogic) GetUser(in *user.GetUserReq) (*user.GetUserResp, error) {
	if in.Id == 0 {
		return nil, status.Error(codes.InvalidArgument, "用户ID不能为空")
	}
	userData, err := l.svcCtx.UserTestModel.FindOne(l.ctx, int64(in.Id))
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "用户不存在")
		}
		return nil, status.Errorf(codes.Internal, "查询用户失败: %v", err)
	}
	return &user.GetUserResp{
		Id:       int32(userData.Id),
		Name:     userData.Name.String,
		Phone:    userData.Phone,
		Nikename: userData.Nikename,
		Gender:   userData.Gender,
		Password: userData.Password,
	}, nil
}
