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

type UpdateUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateUserLogic {
	return &UpdateUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateUserLogic) UpdateUser(req *types.UpdateUserReq) (resp *types.UpdateUserResp, err error) {
	if req.Id == 0 {
		return nil, status.Error(codes.InvalidArgument, "用户ID不能为空")
	}

	if req.Password != "" && len(req.Password) < 6 {
		return nil, status.Error(codes.InvalidArgument, "密码长度必须至少为6位")
	}

	updateUserResp, err := l.svcCtx.User.UpdateUser(l.ctx, &user.UpdateUserReq{
		Id:       req.Id,
		Nikename: req.Nikename,
		Phone:    req.Phone,
		Password: req.Password,
	})

	if err != nil {
		return nil, err
	}

	return &types.UpdateUserResp{Id: updateUserResp.Id}, nil
}
