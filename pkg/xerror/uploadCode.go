package xerror

// UploadError 上传错误码
const UploadError = 2201000

var (
	FileTooLargeErr = NewCodeError(UploadError+1, "文件大小超过限制")
	FileTypeErr     = NewCodeError(UploadError+2, "不支持的文件类型")
	FileUploadErr   = NewCodeError(UploadError+3, "上传文件失败了")
)
