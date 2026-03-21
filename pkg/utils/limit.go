package utils

import (
	"context"
	"fmt"
	"github.com/ronincoder666/goim/pkg/conf"
	"github.com/spf13/cast"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/kv"

	"sync"
)

// Limit 限流器结构体
// 支持多级限流配置，基于错误次数触发禁止机制
type Limit struct {
	Conf  []conf.Limit // 限流配置列表，支持多级配置
	Type  string       // 限制类型，如账号 account、IP等
	Scene string       // 使用场景，如登录 login、验证码 captcha 等
	store kv.Store     // KV存储接口，用于持久化计数和禁止状态
}

var (
	once  sync.Once
	store kv.Store
)

func InitStore(c cache.ClusterConf) {
	once.Do(func() { store = kv.NewStore(c) })
}
func GetStore() kv.Store {
	return store
}

// NewLimit 创建限流器实例
// 参数:
//   - c: 自定义限流配置，如果为空则使用默认配置
//   - scene: 使用场景标识
//   - t: 限制类型标识
//   - defaultC: 默认限流配置
//   - store: KV存储实例
//
// 返回:
//   - *Limit: 限流器实例
func NewLimit(c []conf.Limit, scene string, t string, defaultC []conf.Limit) *Limit {
	if len(c) == 0 {
		c = defaultC // 如果自定义配置为空，使用默认配置
	}
	return &Limit{
		Conf:  c,
		Type:  t,
		Scene: scene,
		store: GetStore(),
	}
}

// genCountKey 生成计数器存储键
// 键格式: "limit:{scene}:{type}:count:{层级索引}:{具体标识}"
// 参数:
//   - i: 配置层级索引，对应Conf数组的下标
//   - key: 具体限制标识，如账号ID、IP地址等
//
// 返回:
//   - string: 完整的计数器键
func (l Limit) genCountKey(i int, key string) string {
	return fmt.Sprintf("limit:%s:%s:count:%v:%s", l.Scene, l.Type, i, key)
}

// genForbiddenKey 生成禁止状态存储键
// 键格式: "limit:{scene}:{type}:forbidden:{具体标识}"
// 参数:
//   - key: 具体限制标识
//
// 返回:
//   - string: 完整的禁止状态键
func (l Limit) genForbiddenKey(key string) string {
	return fmt.Sprintf("limit:%s:%s:forbidden:%s", l.Scene, l.Type, key)
}

// CheckLimit 检查指定标识是否被限制
// 用于在操作前检查是否因频繁错误而被禁止
// 参数:
//   - ctx: 上下文，用于超时控制
//   - key: 具体限制标识
//
// 返回:
//   - bool: true表示被限制，false表示正常
func (l Limit) CheckLimit(ctx context.Context, key string) bool {
	// 查询禁止状态
	cacheKey := l.genForbiddenKey(key)
	ret, err := l.store.GetCtx(ctx, cacheKey)
	if err != nil {
		// 查询出错时默认不限制，避免影响正常业务
		return false
	}
	// 如果禁止键存在值，说明被限制
	if ret != "" {
		return true
	}
	// 否则正常
	return false
}

// CleanLimit 清理指定标识的限制状态
// 用于手动解除限制，如验证成功后解除登录限制
// 参数:
//   - ctx: 上下文
//   - key: 具体限制标识
//
// 返回:
//   - error: 删除操作可能出现的错误
func (l Limit) CleanLimit(ctx context.Context, key string) error {
	// 删除禁止状态键
	cacheKey := l.genForbiddenKey(key)
	_, err := l.store.DelCtx(ctx, cacheKey)
	if err != nil {
		logx.WithContext(ctx).Error(err)
	}
	return err
}

// LimitIt 执行限流逻辑，在操作失败时调用
// 实现多级限流：每级配置独立计数，达到阈值后设置禁止
// 参数:
//   - ctx: 上下文
//   - key: 具体限制标识
//
// 返回:
//   - error: 限流过程中可能出现的错误
func (l Limit) LimitIt(ctx context.Context, key string) error {
	// 遍历所有限流配置层级
	for i, v := range l.Conf {
		// 生成当前层级的计数器键
		cacheKey := l.genCountKey(i, key)
		ret, err := l.store.GetCtx(ctx, cacheKey)
		if ret == "" {
			// 计数器不存在，初始化计数器为1
			err = l.store.SetexCtx(ctx, cacheKey, "1", v.Timeout)
			if err != nil {
				logx.WithContext(ctx).Error(err)
				return err
			}
			// 继续检查下一层级
			continue
		}
		// 计数器存在，错误次数+1
		_, err = l.store.Incr(cacheKey)
		if err != nil {
			logx.WithContext(ctx).Error(err)
		}
		// 重置计数器过期时间
		err = l.store.ExpireCtx(ctx, cacheKey, v.Timeout)
		if err != nil {
			logx.WithContext(ctx).Error(err)
		}
		// 检查是否达到触发禁止的条件，如果达到封禁的次数,则添加封禁
		if cast.ToInt(ret)+1 >= v.TriggerTime {
			// 生成禁止状态键并设置禁止时间
			cacheKey := l.genForbiddenKey(key)
			err = l.store.SetexCtx(ctx, cacheKey, cast.ToString(v.ForbiddenTime), v.ForbiddenTime)
			if err != nil {
				logx.WithContext(ctx).Error(err)
			}
		}
		// 限流处理完成，返回
		return nil
	}
	// 遍历结束，没有达到触发禁止的条件，返回空
	return nil
}
