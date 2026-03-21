package cache

import (
	"context"
	"encoding/json"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/kv"
)

// Captcha 验证码管理结构体
// 负责验证码的存储、验证和生命周期管理
type Captcha struct {
	// 键值存储接口
	store kv.Store
}

// NewCaptcha 创建验证码管理器实例
// 参数:
//   - store: 键值存储实例，提供缓存功能
//
// 返回:
//   - *Captcha: 验证码管理器指针
func NewCaptcha(store kv.Store) *Captcha {
	return &Captcha{
		store: store,
	}
}

// GenKey 生成验证码存储的键名
// 键格式: captcha:{Type}:{Use}:{codeID}
// 参数:
//   - Type: 验证码类型（如：image, sms, email）
//   - Use: 验证码用途（如：login, register, reset_pwd）
//   - codeID: 验证码唯一标识符
//
// 返回:
//   - string: 格式化后的键名
func (c *Captcha) GenKey(Type, Use, codeID string) string {
	return "captcha:" + Type + ":" + Use + ":" + codeID
}

// Verify 验证验证码有效性
// 流程: 获取验证码 -> 删除缓存 -> 比对验证码 -> 返回账户信息
// 参数:
//   - ctx: 上下文，用于超时控制
//   - Type: 验证码类型
//   - Use: 验证码用途
//   - codeID: 验证码ID
//   - code: 待验证的验证码
//
// 返回:
//   - string: 验证成功返回账户名，失败返回空字符串
func (c *Captcha) Verify(ctx context.Context, Type, Use, codeID, code string) string {
	key := c.GenKey(Type, Use, codeID)
	logx.Infof("验证码: %s", key)
	// 从缓存获取验证码数据
	val, err := c.store.GetCtx(ctx, key)
	logx.Infof("验证码数据: %s", val)
	if err != nil || val == "" {
		// 验证码不存在或获取失败
		return ""
	}
	// 验证成功后立即删除验证码，防止重复使用
	// c.store.DelCtx(ctx, key)

	// 解析存储的JSON数据
	body := map[string]string{}
	json.Unmarshal([]byte(val), &body)
	logx.Infof("解析后的验证码数据: %s", body)
	// 比对验证码
	if body["code"] == code {
		// 返回空格表示验证成功但无账户信息
		if body["account"] == "" {
			return " "
		}
		// 返回关联的账户信息
		return body["account"]
	}
	// 验证码不匹配
	return ""
}

// Store 存储验证码到缓存
// 参数:
//   - ctx: 上下文
//   - Type: 验证码类型
//   - Use: 验证码用途
//   - codeID: 验证码ID
//   - code: 验证码值
//   - account: 关联账户（可选）
//   - expire: 过期时间（秒）
//
// 返回:
//   - error: 存储失败时返回错误
func (c *Captcha) Store(ctx context.Context, Type, Use, codeID, code string, account string, expire int64) error {
	// 构造存储的数据结构
	body := map[string]interface{}{
		"code":    code,    // 验证码值
		"account": account, // 关联账户信息
	}
	// 序列化为JSON字符串
	bodyStr, _ := json.Marshal(body)
	// 存储到缓存，设置过期时间
	return c.store.SetexCtx(ctx, c.GenKey(Type, Use, codeID), string(bodyStr), int(expire))
}
