package logic

import (
	"context"

	"github.com/ronincoder666/goim/usersrv/rpc/internal/svc"
	"github.com/ronincoder666/goim/usersrv/rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type UploadFileLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUploadFileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UploadFileLogic {
	return &UploadFileLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 单次文件上传（适合小文件 < 5MB）最终存储到 MinIO 中
func (l *UploadFileLogic) UploadFile(in *user.UploadFileReq) (*user.UploadFileResp, error) {
	// todo: add your logic here and delete this line

	return &user.UploadFileResp{}, nil
}
