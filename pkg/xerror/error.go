package xerror

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"os"
	"runtime"
	"strings"
)

// ErrorCode 全局错误码映射表
var ErrorCode = map[int64]string{}

func NewCodeError(code int64, msg string) *CodeError {
	// 判断错误码是否已经存在，如果存在panic
	if _, exists := ErrorCode[code]; exists {
		panic("error code already exists: " + msg)
	}
	ErrorCode[code] = msg
	return &CodeError{
		Code: code,
		Msg:  msg,
	}
}

// NewDefaultError 创建默认错误
// 使用预定义的 DefaultErr 错误码，只设置特定消息
func NewDefaultError(msg string) error {
	return DefaultErr.WithMsg(msg)
}

// CodeError 核心错误结构体 包含错误码、错误消息、详细信息和调用栈
type CodeError struct {
	// 错误码，用来标识错误类型
	Code int64 `json:"code"`
	// 错误消息
	Msg string `json:"msg"`
	// 错误详情，用来调试和日志记录
	Details []string `json:"details,omitempty"`
	// 调用栈信息，帮助定位错误发生位置
	Stack []string `json:"stack,omitempty"`
}

// RpcError rpc错误接口标识，用来识别gRPC错误类型
type RpcError interface {
	// GRPCStatus 获取 grpc 状态
	GRPCStatus() *status.Status
}

// ToGrpcError 将 CodeError 转换为 gRPC 错误
// 根据错误码映射到对应的 gRPC 状态码，并返回 gRPC 错误对象
func (c CodeError) ToGrpcError() error {
	code := codes.Unknown
	switch c.Code {
	// 业务失败错误，映射为Aborted（需要回滚）
	case FailureErr.Code:
		code = codes.Aborted
	// 任务还在进行中错误，映射为 FailedPrecondition
	case OnGoing.Code:
		code = codes.FailedPrecondition
	}
	// 创建gRPC状态并返回错误
	s := status.New(code, c.Error())
	return s.Err()
}

// WithMsg 设置错误消息（替换原有消息）
// 用来创建具有特定消息的错误实例
func (c CodeError) WithMsg(msg string) *CodeError {
	c.Msg = msg
	return &c
}

// WithMsgf 使用格式化字符串设置错误消息
// 支持参数化消息，便于动态生成错误描述
func (c CodeError) WithMsgf(format string, a ...any) *CodeError {
	c.Msg = fmt.Sprintf(format, a...)
	return &c
}

// AddMsg 追加错误消息（在原有消息后追加）
// 用于错误链，保留原始错误信息的同时添加新信息
func (c CodeError) AddMsg(msg string) *CodeError {
	c.Msg = c.Msg + ":" + msg
	return &c
}

// AddMsgf 使用格式化字符串追加错误消息
// 支持参数化追加消息
func (c CodeError) AddMsgf(format string, a ...any) *CodeError {
	c.Msg = c.Msg + ":" + fmt.Sprintf(format, a...)
	return &c
}

// AddDetail 添加错误详细信息
// 用来记录调试信息，如参数值、上下文信息等，同时会自动记录调用栈信息
func (c CodeError) AddDetail(msg ...any) *CodeError {
	// 添加上下文详情信息
	c.Details = append(c.Details, fmt.Sprint(msg...))
	// 自动记录调用栈，便于问题定位 跳过2层调用栈，记录3层深度
	c.Stack = append(c.Stack, stack(2, 3))
	return &c
}

// WithStack 手动添加调用栈信息
// 可指定跳过层数，用来在特定位置记录栈信息
func (c CodeError) WithStack(skip int) *CodeError {
	c.Stack = append(c.Stack, stack(skip+2, 3))
	return &c
}

// AddDetailf 使用格式化字符串添加错误详情
// 便于格式化记录复杂的调试信息
func (c CodeError) AddDetailf(format string, a ...any) *CodeError {
	c.Details = append(c.Details, fmt.Sprintf(format, a...))
	return &c
}

// GetDetailMsg 获取完整的错误详情消息
// 包含错误消息和所有详细信息，用来日志记录
func (c *CodeError) GetDetailMsg() string {
	if c == nil {
		return OK.GetDetailMsg()
	}
	if len(c.Details) == 0 {
		return c.GetMsg() // 无详情信息，返回基础消息
	}
	// 格式化完整错误信息
	return fmt.Sprintf("msg=%s,detail=%v", c.Msg, c.Details)
}

// GetCode 获取错误代码
// 如果错误为nil，返回成功代码(0)
func (c *CodeError) GetCode() int64 {
	if c == nil {
		//如果没错误,则是成功
		return OK.Code
	}
	return c.Code
}

// GetMsg 获取错误消息
// 如果错误为nil，返回成功消息
func (c *CodeError) GetMsg() string {
	if c == nil {
		return OK.GetMsg()
	}
	return c.Msg
}

// Error 实现 error 接口，返回 JSON 格式的错误信息
// 用来错误序列化，方便网络传输和日志记录
func (c CodeError) Error() string {
	// 序列化时清除栈信息，避免数据过大
	c.Stack = nil
	// 返回 JSON 格式的错误信息
	ret, _ := json.Marshal(c)
	return string(ret)
}

// Equal 比较两个错误是否相同（基于错误码）
// 用来错误类型判断，不关心错误消息内容
func (c CodeError) Equal(err error) bool {
	// 比较错误码是否相等
	return Compare(c, err)
}

// FormatStr 从 JSON 字符串解析 CodeError
// 用来反序列化网络传输或存储的错误信息
func FormatStr(errs string) (*CodeError, error) {
	var ret CodeError
	// 解析 JSON 字符串
	err := json.Unmarshal([]byte(errs), &ret)
	return &ret, err
}

// Format 将任意错误转换为标准 CodeError
// 支持多种错误类型转换，提供统一的错误处理接口
func Format(errs error) *CodeError {
	if errs == nil {
		return nil
	}
	switch errs.(type) {
	// 值类型的 CodeError
	case CodeError:
		e := errs.(CodeError)
		return &e
	// 指针类型的 CodeError
	case *CodeError:
		return errs.(*CodeError)
	//如果是 gRPC 类型的错误
	case RpcError:
		// 获取 gRPC 状态
		s, _ := status.FromError(errs)
		if s.Code() != codes.Unknown {
			// 非自定义 gRPC 错误，包装为系统错误
			// 只有自定义的错误, gRPC 才会返回 unknown 错误码
			err := fmt.Sprintf("rpc err detail is nil|err=%#v", s)
			return SystemErr.AddDetail(err)
		}
		var ret CodeError
		// 自定义 gRPC 错误，从消息中解析原始 CodeError
		err := json.Unmarshal([]byte(s.Message()), &ret)
		if err != nil {
			return SystemErr.AddDetail(err)
		}
		return &ret
	default:
		// 其他类型错误
		var ce CodeError
		err := json.Unmarshal([]byte(errs.Error()), &ce)
		if err != nil {
			// 无法解析的错误，包装为系统错误
			return SystemErr.AddDetail(errs.Error())
		}
		// 否则，包装为默认错误
		return DefaultErr.AddDetail(errs)
	}
}

// Compare 比较两个错误的错误码是否相同，用来错误类型匹配判断
func Compare(err1 error, err2 error) bool {
	if err2 == nil && err1 == nil {
		return true
	}
	if err1 == nil || err2 == nil {
		return false
	}
	return Format(err1).Code == Format(err2).Code
}

// Is 错误链判断，检查错误是否包含特定错误
// 使用标准库的errors.Is进行判断
func Is(err, target error) bool {
	return errors.Is(err, target)
}

// Must 致命错误检查，如果err不为nil则退出程序
// 用来处理不可恢复的错误情况
func Must(err error, msg string) {
	if err != nil {
		logx.Errorf("出现程序退出的严重错误: %v, err: %v, stack: %v", msg, err, stack(2, 3))
		os.Exit(-1)
	}
}

// stack 获取调用栈信息
// skip: 跳过的调用层数（从调用stack的函数开始计算）
// len: 最大栈深度（0表示不限制深度）
func stack(skip int, len int) string {
	// 创建足够大的切片来存储程序计数器（PC）值
	// 每个PC值对应一个函数调用帧
	var pc = make([]uintptr, 20)
	// 获取当前goroutine的调用栈信息
	// skip+1: 跳过runtime.Callers和stack函数本身的调用帧
	// 返回实际获取到的调用帧数量
	n := runtime.Callers(skip+1, pc)
	// 如果指定了最大深度且实际帧数超过限制，则截断
	if len != 0 && n > len {
		n = len
	}
	// 初始化栈信息切片，预分配 n+1 的容量避免扩容
	var stacks = make([]string, 0, n+1)
	// 遍历所有获取到的调用帧
	for i := 0; i < n; i++ {
		// 根据PC值获取对应的函数信息
		// pc[i]-1: 调整PC值指向调用指令而不是下一条指令
		f := runtime.FuncForPC(pc[i] - 1)
		// 获取函数所在的文件名和行号
		file, line := f.FileLine(pc[i] - 1)
		// 格式化栈信息：文件名和行号
		s := fmt.Sprintf("[%s:%d]", file[0:], line)
		// 将格式化后的栈信息添加到切片中
		stacks = append(stacks, s)
	}
	// 用"--"连接所有栈信息，形成完整的调用链
	return strings.Join(stacks, "--")
}
