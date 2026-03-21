package logic

import (
	"context"

	"github.com/ronincoder666/goim/usersrv/rpc/internal/svc"
	"github.com/ronincoder666/goim/usersrv/rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type UploadFileStreamLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUploadFileStreamLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UploadFileStreamLogic {
	return &UploadFileStreamLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 流式文件上传（适合大文件）最终存储到 MinIO 中
func (l *UploadFileStreamLogic) UploadFileStream(stream user.UserManage_UploadFileStreamServer) error {
	// todo: add your logic here and delete this line

	return nil
}
