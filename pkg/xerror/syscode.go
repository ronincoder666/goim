package xerror

// SysError 系统错误码
const SysError = 110000

var (
	OK                  = NewCodeError(200, "成功")
	DefaultErr          = NewCodeError(SysError+1, "默认错误")
	TokenExpiredErr     = NewCodeError(SysError+2, "token 已经过期")
	TokenFormedErr      = NewCodeError(SysError+3, "token 格式错误")
	TokenInvalidErr     = NewCodeError(SysError+4, "token 违法")
	TokenNotValidYetErr = NewCodeError(SysError+5, "token 暂未生效")
	ParameterErr        = NewCodeError(SysError+6, "参数错误")
	SystemErr           = NewCodeError(SysError+7, "系统错误")
	DatabaseErr         = NewCodeError(SysError+8, "数据库错误")
	NotFindErr          = NewCodeError(SysError+9, "未查询到任何信息")
	DuplicateErr        = NewCodeError(SysError+10, "参数重复")
	SignatureExpiredErr = NewCodeError(SysError+11, "签名已经过期")
	PermissionsErr      = NewCodeError(SysError+12, "权限不足")
	NotRealizeErr       = NewCodeError(SysError+13, "暂未实现")
	PanicErr            = NewCodeError(SysError+14, "系统异常，请稍后重试")
	NotEnableErr        = NewCodeError(SysError+15, "暂未启用")
	OnGoing             = NewCodeError(SysError+16, "正在执行中")
	FailureErr          = NewCodeError(SysError+17, "执行失败,需要回滚")
)
