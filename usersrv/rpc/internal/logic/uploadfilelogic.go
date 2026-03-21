package logic

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"github.com/minio/minio-go/v7"
	"github.com/ronincoder666/goim/pkg/xerror"
	"path/filepath"
	"strings"
	"time"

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

// UploadFile 单次文件上传（适合小文件 < 5MB）最终存储到 MinIO 中
func (l *UploadFileLogic) UploadFile(in *user.UploadFileReq) (*user.UploadFileResp, error) {
	// 添加调试日志
	l.Infof("收到上传请求: category=%s, filename=%s, file_size=%d, content_type=%s, data_len=%d",
		in.Category, in.Filename, in.FileSize, in.ContentType, len(in.FileData))

	// 参数验证
	if err := l.validateUploadRequest(in); err != nil {
		return nil, err
	}

	// 确定存储桶和路径
	bucket, objectPath := l.getStoragePath(in)
	l.Infof("选择的存储桶: %s, 对象路径: %s", bucket, objectPath)

	// 计算文件 MD5
	hash := md5.New()
	hash.Write(in.FileData)
	md5Hash := hex.EncodeToString(hash.Sum(nil))
	l.Infof("计算MD5: %s", md5Hash) // 调试MD5计算

	// 上传文件到 MinIO
	fileSize := int64(len(in.FileData))
	uploadInfo, err := l.svcCtx.MinIO.PutObject(l.ctx, bucket, objectPath,
		strings.NewReader(string(in.FileData)), fileSize, minio.PutObjectOptions{
			ContentType: in.ContentType,
			UserMetadata: map[string]string{
				"category":    in.Category,
				"upload-time": time.Now().Format(time.RFC3339),
				"md5":         md5Hash,
			},
		})

	if err != nil {
		fmt.Printf("❌ 上传失败: %v\n", err)
		l.Errorf("❌ 上传文件到 MinIO 失败: %v, 错误类型: %T", err)
		// 详细的错误信息提取
		if minioErr, ok := err.(minio.ErrorResponse); ok {
			fmt.Printf("MinIO错误: Code=%s, Message=%s\n", minioErr.Code, minioErr.Message)
			l.Errorf("MinIO 错误详情:")
			l.Errorf("  Code: %s", minioErr.Code)
			l.Errorf("  Message: %s", minioErr.Message)
			l.Errorf("  Bucket: %s", minioErr.BucketName)
			l.Errorf("  Key: %s", minioErr.Key)
			l.Errorf("  Resource: %s", minioErr.Resource)
			l.Errorf("  RequestID: %s", minioErr.RequestID)
			l.Errorf("  HostID: %s", minioErr.HostID)
		}
		return nil, xerror.FileUploadErr.AddMsg("文件上传失败")
	}

	l.Infof("✓ 文件上传成功: %s, 大小: %d bytes", uploadInfo.Key, fileSize)

	// 构建文件访问 URL
	fileURL := l.generateFileURL(bucket, objectPath)

	return &user.UploadFileResp{
		Code:    200,
		Message: "文件上传成功",
		Data: &user.FileInfo{
			FileId:      l.generateFileID(in.Filename),
			Filename:    in.Filename,
			FileUrl:     fileURL,
			MinioKey:    objectPath,
			FileSize:    fileSize,
			ContentType: in.ContentType,
			UploadTime:  time.Now().Format("2006-01-02 15:04:05"),
			Category:    in.Category,
			Md5Hash:     md5Hash,
		},
	}, nil
}

func (l *UploadFileLogic) validateUploadRequest(in *user.UploadFileReq) error {
	// 检查文件大小
	if in.FileSize > l.svcCtx.Config.Upload.MaxFileSize {
		l.Errorf("文件大小不能超过 %dMB", l.svcCtx.Config.Upload.MaxFileSize/(1024*1024))
		return xerror.FileTooLargeErr.AddMsgf("文件大小不能超过 %dMB",
			l.svcCtx.Config.Upload.MaxFileSize/(1024*1024))
	}

	// 检查文件类型
	if !l.isAllowedFileType(in.ContentType) {
		l.Errorf("不支持的文件类型: %s", in.ContentType)
		return xerror.FileTypeErr.AddMsgf("不支持的文件类型: %s", in.ContentType)
	}

	// 检查文件数据
	if len(in.FileData) == 0 {
		l.Errorf("文件数据不能为空: %d", len(in.FileData))
		return xerror.ParameterErr.AddMsg("文件数据不能为空")
	}
	return nil
}

// isAllowedFileType 检查文件类型
func (l *UploadFileLogic) isAllowedFileType(contentType string) bool {
	l.Infof("检查文件类型: %s, 支持的文件类型列表: %s", contentType, l.svcCtx.Config.Upload.AllowedTypes)
	for _, allowedType := range l.svcCtx.Config.Upload.AllowedTypes {
		if strings.HasPrefix(contentType, allowedType) {
			return true
		}
	}
	return false
}

// getStoragePath 确定存储桶和路径
func (l *UploadFileLogic) getStoragePath(in *user.UploadFileReq) (string, string) {
	// 确定存储桶
	bucket := in.Bucket
	if bucket == "" {
		if in.Category == "avatar" {
			// 头像存储桶
			bucket = l.svcCtx.Config.MinIO.AvatarBucket
			l.Infof("使用头像存储桶: %s", bucket)
		} else {
			// 默认存储桶
			bucket = l.svcCtx.Config.MinIO.DefaultBucket
			l.Infof("使用默认存储桶: %s", bucket)
		}
	}

	// 生成存储路径
	var objectPath string
	timestamp := time.Now().Unix()
	if in.Category == "avatar" {
		// 头像文件路径: avatars/filename
		ext := filepath.Ext(in.Filename)
		filename := fmt.Sprintf("avatar_%d%s", timestamp, ext)
		objectPath = fmt.Sprintf("%s/%s", l.svcCtx.Config.Upload.AvatarPath, filename)
		l.Infof("生成头像路径: %s", objectPath)
	} else {
		// 其他文件路径: category/timestamp_filename
		objectPath = fmt.Sprintf("%s/%d_%s", in.Category, timestamp, in.Filename)
		l.Infof("生成普通文件路径: %s", objectPath)
	}

	return bucket, objectPath

}

// generateFileURL 生成文件访问 URL
func (l *UploadFileLogic) generateFileURL(bucket, objectPath string) string {
	// 这里可以根据需要配置为 MinIO 的公共 URL 或通过网关访问
	return fmt.Sprintf("http://%s/%s/%s",
		l.svcCtx.Config.MinIO.Endpoint, bucket, objectPath)
}

// generateFileID 生成文件ID
func (l *UploadFileLogic) generateFileID(filename string) string {
	timestamp := time.Now().UnixNano()
	hash := md5.Sum([]byte(fmt.Sprintf("%s_%d", filename, timestamp)))
	return hex.EncodeToString(hash[:])
}
