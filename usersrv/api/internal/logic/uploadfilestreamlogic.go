// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/ronincoder666/goim/usersrv/api/internal/svc"
	"github.com/ronincoder666/goim/usersrv/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UploadFileStreamLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUploadFileStreamLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UploadFileStreamLogic {
	return &UploadFileStreamLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UploadFileStreamLogic) UploadFileStream(req *types.UploadFileStreamReq) (resp *types.BaseResp, err error) {
	// todo: add your logic here and delete this line

	return
}
