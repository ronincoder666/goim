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

type DeleteUserLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewDeleteUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteUserLogic {
	return &DeleteUserLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *DeleteUserLogic) DeleteUser(in *user.DeleteUserReq) (*user.DeleteUserResp, error) {
	if in.Id == 0 {
		return nil, status.Error(codes.InvalidArgument, "用户ID不能为空")
	}

	// 先查询用户是否存在
	_, err := l.svcCtx.UserTestModel.FindOne(l.ctx, int64(in.Id))
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "用户不存在")
		}
		return nil, status.Errorf(codes.Internal, "查询用户失败: %v", err)
	}

	// 删除用户
	if _, err = l.svcCtx.UserTestModel.Delete(l.ctx, int64(in.Id)); err != nil {
		return nil, status.Errorf(codes.Internal, "删除用户失败: %v", err)
	}
	return &user.DeleteUserResp{Id: in.Id}, nil
}
