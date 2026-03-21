package logic

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"github.com/minio/minio-go/v7"
	"github.com/ronincoder666/goim/pkg/xerror"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/ronincoder666/goim/usersrv/rpc/internal/svc"
	"github.com/ronincoder666/goim/usersrv/rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type UploadFileStreamLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger

	// 流式上传状态
	metadata  *user.FileMetadata
	fileData  []byte
	received  int64
	md5Hash   string
	startTime time.Time
}

func NewUploadFileStreamLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UploadFileStreamLogic {
	return &UploadFileStreamLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// UploadFileStream 流式文件上传（适合大文件）最终存储到 MinIO 中
func (l *UploadFileStreamLogic) UploadFileStream(stream user.UserManage_UploadFileStreamServer) error {
	l.startTime = time.Now()
	l.fileData = make([]byte, 0)

	for {
		// 接收数据
		req, err := stream.Recv()
		if err == io.EOF {
			// 流结束，处理上传
			return l.finalizeUpload(stream)
		}
		if err != nil {
			l.Errorf("接收流数据失败: %v", err)
			return err
		}
		// 处理数据
		if err := l.processStreamData(req); err != nil {
			return err
		}
	}
}

// processStreamData 处理流数据
func (l *UploadFileStreamLogic) processStreamData(req *user.UploadFileStreamReq) error {
	switch data := req.Data.(type) {
	case *user.UploadFileStreamReq_Metadata:
		// 第一个包是元数据
		if l.metadata != nil {
			return xerror.ParameterErr.AddMsg("重复的元数据包")
		}
		l.metadata = data.Metadata

		// 验证元数据
		if err := l.validateMetadata(l.metadata); err != nil {
			return err
		}

		// 预分配内存
		l.fileData = make([]byte, 0, l.metadata.FileSize)
		l.Infof("开始接收文件流: %s, 大小: %d", l.metadata.Filename, l.metadata.FileSize)
	case *user.UploadFileStreamReq_Chunk:
		// 文件数据块
		if l.metadata == nil {
			return xerror.ParameterErr.AddMsg("请先发送元数据")
		}

		// 检查文件大小
		if l.received+int64(len(data.Chunk)) > l.metadata.FileSize {
			return xerror.FileTooLargeErr.AddMsg("文件大小超过限制")
		}

		// 追加数据
		l.fileData = append(l.fileData, data.Chunk...)
		l.received += int64(len(data.Chunk))

		// 计算进度
		progress := float64(l.received) / float64(l.metadata.FileSize) * 100
		if int(progress)%10 == 0 { // 每10%记录一次日志
			l.Infof("文件上传进度: %.1f%%", progress)
		}

	default:
		return xerror.ParameterErr.AddMsg("无效的数据类型")
	}

	return nil
}

// finalizeUpload 处理上传
func (l *UploadFileStreamLogic) finalizeUpload(stream user.UserManage_UploadFileStreamServer) error {
	// 检查元数据
	if l.metadata == nil {
		return xerror.ParameterErr.AddMsg("未收到元数据")
	}
	// 检查文件大小
	if l.received != l.metadata.FileSize {
		return xerror.ParameterErr.AddMsgf("文件大小不匹配，期望: %d, 实际: %d",
			l.metadata.FileSize, l.received)
	}

	// 计算 MD5
	hash := md5.Sum(l.fileData)
	l.md5Hash = hex.EncodeToString(hash[:])

	// 确定存储桶和路径
	bucket, objectPath := l.getStoragePath(l.metadata)

	// 上传到 MinIO
	_, err := l.svcCtx.MinIO.PutObject(l.ctx, bucket, objectPath,
		strings.NewReader(string(l.fileData)), l.metadata.FileSize, minio.PutObjectOptions{
			ContentType: l.metadata.ContentType,
			UserMetadata: map[string]string{
				"category":    l.metadata.Category,
				"upload-time": time.Now().Format(time.RFC3339),
				"md5":         l.md5Hash,
				"upload-mode": "stream",
			},
		})

	if err != nil {
		l.Errorf("流式上传文件到 MinIO 失败: %v", err)
		return xerror.FileUploadErr.AddMsg("文件上传失败")
	}

	// 生成文件访问 URL
	fileURL := l.generateFileURL(bucket, objectPath)

	uploadTime := time.Since(l.startTime).Seconds()
	l.Infof("流式上传完成: %s, 大小: %d, 耗时: %.2fs",
		l.metadata.Filename, l.metadata.FileSize, uploadTime)

	// 发送响应
	return stream.SendAndClose(&user.UploadFileResp{
		Code:    200,
		Message: "文件上传成功",
		Data: &user.FileInfo{
			FileId:      l.generateFileID(l.metadata.Filename),
			Filename:    l.metadata.Filename,
			FileUrl:     fileURL,
			MinioKey:    objectPath,
			FileSize:    l.metadata.FileSize,
			ContentType: l.metadata.ContentType,
			UploadTime:  time.Now().Format("2006-01-02 15:04:05"),
			Category:    l.metadata.Category,
			Md5Hash:     l.md5Hash,
		},
	})
}

// validateMetadata 验证上传请求
func (l *UploadFileStreamLogic) validateMetadata(metadata *user.FileMetadata) error {
	// 检查文件大小
	if metadata.FileSize > l.svcCtx.Config.Upload.MaxFileSize {
		return xerror.FileTooLargeErr.AddMsgf("文件大小不能超过 %dMB",
			l.svcCtx.Config.Upload.MaxFileSize/(1024*1024))
	}

	// 检查文件类型
	if !l.isAllowedFileType(metadata.ContentType) {
		return xerror.FileTypeErr.AddMsgf("不支持的文件类型: %s", metadata.ContentType)
	}

	return nil
}

// isAllowedFileType 检查文件类型
func (l *UploadFileStreamLogic) isAllowedFileType(contentType string) bool {
	for _, allowedType := range l.svcCtx.Config.Upload.AllowedTypes {
		if strings.HasPrefix(contentType, allowedType) {
			return true
		}
	}
	return false
}

// getStoragePath 确定存储桶和路径
func (l *UploadFileStreamLogic) getStoragePath(metadata *user.FileMetadata) (string, string) {
	// 确定存储桶
	bucket := metadata.Bucket
	if bucket == "" {
		if metadata.Category == "avatar" {
			// 头像存储桶
			bucket = l.svcCtx.Config.MinIO.AvatarBucket
		} else {
			// 默认存储桶
			bucket = l.svcCtx.Config.MinIO.DefaultBucket
		}
	}

	// 生成存储路径
	var objectPath string
	if metadata.Category == "avatar" {
		// 头像文件路径: avatars/user_id/filename
		ext := filepath.Ext(metadata.Filename)
		filename := fmt.Sprintf("avatar_%s", ext)
		objectPath = fmt.Sprintf("%s/%s", l.svcCtx.Config.Upload.AvatarPath, filename)
	} else {
		// 其他文件路径: category/user_id/timestamp_filename
		timestamp := time.Now().Unix()
		objectPath = fmt.Sprintf("%s/%d_%s", metadata.Category, timestamp, metadata.Filename)
	}

	return bucket, objectPath
}

// generateFileURL 生成文件访问URL
func (l *UploadFileStreamLogic) generateFileURL(bucket, objectPath string) string {
	return fmt.Sprintf("http://%s/%s/%s",
		l.svcCtx.Config.MinIO.Endpoint, bucket, objectPath)
}

// generateFileID 生成文件ID
func (l *UploadFileStreamLogic) generateFileID(filename string) string {
	timestamp := time.Now().UnixNano()
	hash := md5.Sum([]byte(fmt.Sprintf("%s_%d", filename, timestamp)))
	return hex.EncodeToString(hash[:])
}
