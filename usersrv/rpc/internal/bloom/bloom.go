package bloom

import (
	"context"
	"fmt"
	"github.com/ronincoder666/goim/usersrv/rpc/internal/config"
	"github.com/zeromicro/go-zero/core/bloom"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"strings"
)

// BloomFilter 布隆过滤器封装
type BloomFilter struct {
	filter *bloom.Filter
	prefix string
}

// NewBloomFilter 创建布隆过滤器实例
func NewBloomFilter(cfg *config.BloomFilterConfig) (*BloomFilter, error) {
	if cfg.ExpectedElements == 0 || cfg.FalsePositiveRate == 0 {
		logx.Infof("布隆过滤器未配置，跳过初始化")
		return nil, nil
	}

	// 验证 Redis 配置
	if cfg.Redis.Host == "" {
		return nil, fmt.Errorf("布隆过滤器Redis配置不能为空")
	}

	// 创建 Redis 连接
	r := redis.New(cfg.Redis.Host, func(r *redis.Redis) {
		r.Pass = cfg.Redis.Pass
		r.Type = cfg.Redis.Type
		//r.Addr = cfg.Redis.Host
	})
	// 创建布隆过滤器
	filter := bloom.New(r, cfg.KeyPrefix, cfg.ExpectedElements)
	logx.Infof("布隆过滤器初始化成功, 前缀: %s, 预计元素: %d, 误判率: %f",
		cfg.KeyPrefix, cfg.ExpectedElements, cfg.FalsePositiveRate)
	return &BloomFilter{
		filter: filter,
		prefix: cfg.KeyPrefix,
	}, nil
}

// Add 添加元素
func (b *BloomFilter) Add(key string) error {
	if b == nil || b.filter == nil {
		return fmt.Errorf("布隆过滤器未初始化")
	}
	return b.filter.Add([]byte(key))
}

// Exists 检查元素是否存在
func (b *BloomFilter) Exists(key string) (bool, error) {
	if b == nil || b.filter == nil {
		return false, fmt.Errorf("布隆过滤器未初始化")
	}
	return b.filter.Exists([]byte(key))
}

// AddEmail 添加邮箱
func (b *BloomFilter) AddEmail(email string) error {
	key := fmt.Sprintf("email:%s", strings.ToLower(strings.TrimSpace(email)))
	return b.Add(key)
}

// ExistsEmail 检查邮箱是否存在
func (b *BloomFilter) ExistsEmail(email string) (bool, error) {
	key := fmt.Sprintf("email:%s", strings.ToLower(strings.TrimSpace(email)))
	return b.Exists(key)
}

// AddPhone 添加手机号
func (b *BloomFilter) AddPhone(phone string) error {
	key := fmt.Sprintf("phone:%s", strings.TrimSpace(phone))
	return b.Add(key)
}

// ExistsPhone 检查手机号是否存在
func (b *BloomFilter) ExistsPhone(phone string) (bool, error) {
	key := fmt.Sprintf("phone:%s", strings.TrimSpace(phone))
	return b.Exists(key)
}

// AddInt64 添加int64类型元素
func (b *BloomFilter) AddInt64(id int64) error {
	return b.Add(fmt.Sprintf("%d", id))
}

// ExistsInt64 检查int64类型元素是否存在
func (b *BloomFilter) ExistsInt64(id int64) (bool, error) {
	return b.Exists(fmt.Sprintf("%d", id))
}

// AddWithCtx 带上下文的添加
func (b *BloomFilter) AddWithCtx(ctx context.Context, key string) error {
	// 如果有需要上下文的方法，这里可以扩展
	return b.Add(key)
}

// ExistsWithCtx 带上下文的检查
func (b *BloomFilter) ExistsWithCtx(ctx context.Context, key string) (bool, error) {
	return b.Exists(key)
}
