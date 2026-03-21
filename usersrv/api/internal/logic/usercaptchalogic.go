// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"github.com/ronincoder666/goim/usersrv/rpc/usermanage"

	"github.com/ronincoder666/goim/usersrv/api/internal/svc"
	"github.com/ronincoder666/goim/usersrv/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserCaptchaLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserCaptchaLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserCaptchaLogic {
	return &UserCaptchaLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// UserCaptcha 生成并获取验证码
func (l *UserCaptchaLogic) UserCaptcha(req *types.UserCaptchaReq) (resp *types.BaseResp, err error) {
	l.Infof("生成并获取验证码 UserCaptchaReq: %+v", req)
	UserCaptchaResp, err := l.svcCtx.UserManage.UserCaptcha(l.ctx, &usermanage.UserCaptchaReq{
		Account: req.Account,
		Type:    req.Type,
		Use:     req.Use,
		Code:    req.Code,
		CodeID:  req.CodeID,
	})

	if err != nil {
		return nil, err
	}
	l.Infof("生成并获取验证码 UserCaptchaResq: %+v", UserCaptchaResp)
	return &types.BaseResp{
		Code:    200,
		Message: "获取验证码成功",
		Data: &types.UserCaptchaResp{
			Code:   UserCaptchaResp.Code,
			CodeID: UserCaptchaResp.CodeID,
			Expire: UserCaptchaResp.Expire,
		},
	}, nil
}
