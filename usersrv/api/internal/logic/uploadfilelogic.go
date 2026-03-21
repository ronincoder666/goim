// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"encoding/base64"
	"fmt"
	"github.com/ronincoder666/goim/usersrv/rpc/user"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"github.com/ronincoder666/goim/usersrv/api/internal/svc"
	"github.com/ronincoder666/goim/usersrv/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UploadFileLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUploadFileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UploadFileLogic {
	return &UploadFileLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// UploadFile 文件上传
func (l *UploadFileLogic) UploadFile(req *types.UploadFileReq, file multipart.File, header *multipart.FileHeader) (resp *types.BaseResp, err error) {
	startTime := time.Now()
	// 获取文件名
	filename := header.Filename
	// 读取文件数据
	fileData, err := io.ReadAll(file)
	if err != nil {
		l.Errorf("读取上传文件失败: %v", err)
		return nil, err
	}

	// 获取文件大小
	fileSize := int64(len(fileData))

	// 获取文件类型
	contentType := header.Header.Get("Content-Type")
	if contentType == "" {
		// 根据文件扩展名推断内容类型
		contentType = l.getContentTypeByExtension(filename)
	}

	// 验证文件类型
	if !l.isAllowedFileType(contentType) {
		return nil, fmt.Errorf("不支持的文件类型: %s", contentType)
	}

	// Base64编码文件数据
	fileDataBase64 := base64.StdEncoding.EncodeToString(fileData)

	l.Infof("开始上传文件: %s, 大小: %d, 类型: %s, 分类: %s",
		filename, fileSize, contentType, req.Category)

	// 调用 RPC 服务
	rpcResp, err := l.svcCtx.UserManage.UploadFile(l.ctx, &user.UploadFileReq{
		Filename:    filename,
		FileData:    []byte(fileDataBase64),
		ContentType: contentType,
		FileSize:    fileSize,
		Category:    req.Category,
	})

	if err != nil {
		l.Errorf("调用 RPC 上传服务失败: %v", err)
		return nil, err
	}

	// 计算上传耗时
	uploadTime := time.Since(startTime).Seconds()
	l.Infof("文件上传完成: %s, 大小: %d, 耗时: %.2fs",
		filename, fileSize, uploadTime)

	// 转换 RPC 响应为 API 响应
	return &types.BaseResp{
		Code:    200,
		Message: "上传成功",
		Data: &types.UploadFileResp{
			Code:    rpcResp.Code,
			Message: rpcResp.Message,
			Data: types.FileInfo{
				FileID:      rpcResp.Data.FileId,
				FileName:    rpcResp.Data.Filename,
				FileUrl:     rpcResp.Data.FileUrl,
				MinioKey:    rpcResp.Data.MinioKey,
				FileSize:    rpcResp.Data.FileSize,
				ContentType: rpcResp.Data.ContentType,
				UploadTime:  rpcResp.Data.UploadTime,
				Category:    rpcResp.Data.Category,
				Md5Hash:     rpcResp.Data.Md5Hash,
			},
		},
	}, nil
}

// isAllowedFileType 检查文件类型是否允许
func (l *UploadFileLogic) isAllowedFileType(contentType string) bool {
	// 如果没有配置允许的类型，则允许所有类型
	if len(l.svcCtx.Config.Upload.AllowedTypes) == 0 {
		return true
	}

	for _, allowedType := range l.svcCtx.Config.Upload.AllowedTypes {
		if strings.HasPrefix(contentType, allowedType) {
			return true
		}
	}
	return false
}

// getContentTypeByExtension 根据文件扩展名获取内容类型
func (l *UploadFileLogic) getContentTypeByExtension(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".bmp":
		return "image/bmp"
	case ".webp":
		return "image/webp"
	case ".pdf":
		return "application/pdf"
	case ".txt":
		return "text/plain"
	case ".doc":
		return "application/msword"
	case ".docx":
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case ".xls":
		return "application/vnd.ms-excel"
	case ".xlsx":
		return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	case ".mp4":
		return "video/mp4"
	case ".avi":
		return "video/x-msvideo"
	case ".mov":
		return "video/quicktime"
	default:
		return "application/octet-stream"
	}
}
