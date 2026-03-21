package utils

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"google.golang.org/grpc/metadata"
	"net/http"
)

// UserCtx 用户信息
type UserCtx struct {
	UserID   int64  `json:",string"`    //用户id
	IP       string `json:",omitempty"` //用户的ip地址
	UserName string `json:",omitempty"` //用户名
	Avatar   string `json:",omitempty"` // 头像
	Mail     string `json:",omitempty"` //邮箱
	Phone    string `json:",omitempty"` //手机号
	Token    string `json:",omitempty"` //token
}

const (
	UserInfoKey string = "im-user"
)

// GetUserCtx 使用该函数前必须传了UserCtx
func GetUserCtx(ctx context.Context) *UserCtx {
	val, ok := ctx.Value(UserInfoKey).(*UserCtx)
	if !ok {
		return nil
	}
	return val
}

func SetUserCtx(ctx context.Context, userCtx *UserCtx) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if userCtx == nil {
		return ctx
	}
	info, _ := json.Marshal(userCtx)
	ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs(
		UserInfoKey, base64.StdEncoding.EncodeToString(info),
	))
	return context.WithValue(ctx, UserInfoKey, userCtx)
}

// GetUserCtxNoNil 获取用户信息
func GetUserCtxNoNil(ctx context.Context) *UserCtx {
	if ctx == nil {
		ctx = context.Background()
	}
	// 获取用户信息
	val, ok := ctx.Value(UserInfoKey).(*UserCtx)
	if !ok {
		return &UserCtx{}
	}
	return val
}

// GetHandle 获取请求参数
func GetHandle(r *http.Request, keys ...string) string {
	var val string
	for _, v := range keys {
		val = r.Header.Get(v)
		if val != "" {
			return val
		}
		val = r.URL.Query().Get(v)
		if val != "" {
			return val
		}
	}
	return val
}
