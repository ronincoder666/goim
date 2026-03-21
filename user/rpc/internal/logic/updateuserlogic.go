package logic

import (
	"context"
	"errors"
	//"github.com/ronincoder666/goim/user/models"
	models "github.com/ronincoder666/goim/user/models-gorm"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/ronincoder666/goim/user/rpc/internal/svc"
	"github.com/ronincoder666/goim/user/rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateUserLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateUserLogic {
	return &UpdateUserLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *UpdateUserLogic) UpdateUser(in *user.UpdateUserReq) (*user.UpdateUserResp, error) {
	if in.Id == 0 {
		return nil, status.Error(codes.InvalidArgument, "用户ID不能为空")
	}

	existingUser, err := l.svcCtx.UserTestModel.FindOne(l.ctx, int64(in.Id))
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "用户不存在")
		}
		return nil, status.Errorf(codes.Internal, "查询用户失败: %v", err)
	}

	// 更新用户信息
	if in.Nikename != "" {
		existingUser.Nikename = in.Nikename
	}

	if in.Phone != "" {
		existingUser.Phone = in.Phone
	}

	if in.Gender != "" {
		existingUser.Gender = in.Gender
	}

	if in.Password != "" {
		existingUser.Password = in.Password
	}

	_, err = l.svcCtx.UserTestModel.Update(l.ctx, existingUser.Id, existingUser)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "更新用户失败: %v", err)
	}

	return &user.UpdateUserResp{Id: in.Id}, nil
}
