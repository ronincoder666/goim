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

type DeleteUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteUserLogic {
	return &DeleteUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteUserLogic) DeleteUser(req *types.DeleteUserReq) (resp *types.DeleteUserResp, err error) {
	if req.Id == 0 {
		return nil, status.Error(codes.InvalidArgument, "用户ID不能为空")
	}

	deleteUserResp, err := l.svcCtx.User.DeleteUser(l.ctx, &user.DeleteUserReq{
		Id: req.Id,
	})

	return &types.DeleteUserResp{Id: deleteUserResp.Id}, err
}
