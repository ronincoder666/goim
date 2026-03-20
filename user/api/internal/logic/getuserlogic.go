// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"github.com/ronincoder666/goim/user/rpc/user"

	"github.com/ronincoder666/goim/user/api/internal/svc"
	"github.com/ronincoder666/goim/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserLogic {
	return &GetUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetUserLogic) GetUser(req *types.GetUserReq) (resp *types.GetUserResp, err error) {
	getUserResp, err := l.svcCtx.User.GetUser(l.ctx, &user.GetUserReq{
		Id: req.Id,
	})

	if err != nil {
		return nil, err
	}

	resp = &types.GetUserResp{
		Id:       getUserResp.Id,
		Name:     getUserResp.Name,
		Nikename: getUserResp.Nikename,
		Phone:    getUserResp.Phone,
		Gender:   getUserResp.Gender,
	}
	return
}
