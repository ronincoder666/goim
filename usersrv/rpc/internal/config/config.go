package config

import (
	"github.com/ronincoder666/goim/pkg/conf"
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/zrpc"
	"time"
)

type Config struct {
	zrpc.RpcServerConf

	// minIO 配置
	MinIO MinIOConfig
	// 上传配置
	Upload UploadConfig

	// mysql
	Mysql struct {
		DataSource  string
		MaxIdle     int           `json:",default=64"`  // 连接池中的最大空闲连接数
		MaxOpen     int           `json:",default=100"` // 连接池中的最大连接数
		MaxLifetime time.Duration `json:",default=1h"`  // 连接可被使用的最大时长
	}

	// redis cluster configuration
	Cache cache.ClusterConf

	// 验证码长度
	// 验证码长度
	CaptchaLen int `json:",default=6"`
	// 手机号IP验证码限制
	CaptchaPhoneIpLimit []conf.Limit `json:",optional"`
	// 手机号验证码限制
	CaptchaPhoneAccountLimit []conf.Limit `json:",optional"`
	// 邮箱IP验证码限制
	CaptchaEmailIpLimit []conf.Limit `json:",optional"`
	// 邮箱验证码限制
	CaptchaEmailAccountLimit []conf.Limit `json:",optional"`

	// 用户登录注册选项
	UserOpt struct {
		NeedPhone    bool  `json:",default=true"` //注册是否必须填写手机号
		NeedPassWord bool  `json:",default=true"` //注册是否必须填写密码
		PassLevel    int32 `json:",default=2"`    //用户密码强度级别
	}

	// 布隆过滤器
	BloomFilter BloomFilterConfig

	// 用户token
	UserToken struct {
		AccessSecret string // 签名密钥
		AccessExpire int64  // 过期时间
	}
}

var DefaultIpLimit = []conf.Limit{
	// 5分钟内错误30次,封禁5分钟
	{Timeout: 5 * 60, TriggerTime: 30, ForbiddenTime: 5 * 60},
	// 1个小时内错误100次,封禁一天
	{Timeout: 60 * 60, TriggerTime: 100, ForbiddenTime: 60 * 60 * 24},
	// 5天内错误200次,封禁30天
	{Timeout: 60 * 60 * 24 * 5, TriggerTime: 200, ForbiddenTime: 60 * 60 * 24 * 30},
}

var DefaultAccountLimit = []conf.Limit{
	// 5分钟内错误3次,封禁5分钟
	{Timeout: 5 * 60, TriggerTime: 3, ForbiddenTime: 5 * 60},
	// 1个小时内错误10次,封禁一天
	{Timeout: 60 * 60, TriggerTime: 10, ForbiddenTime: 60 * 60 * 24},
	// 5天内错误20次,封禁30天
	{Timeout: 60 * 60 * 24 * 5, TriggerTime: 20, ForbiddenTime: 60 * 60 * 24 * 30},
}

// MinIOConfig 配置
type MinIOConfig struct {
	Endpoint      string
	AccessKey     string
	SecretKey     string
	UseSSL        bool
	AvatarBucket  string
	DefaultBucket string
}

// UploadConfig 上传配置
type UploadConfig struct {
	MaxFileSize  int64    `json:",default=5242880"`  // 5MB
	MaxMemory    int64    `json:",default=33554432"` // 32MB
	AllowedTypes []string `json:",optional"`
	AvatarPath   string   `json:",default=avatars"`
	ChunkSize    int64    `json:",default=1048576"` // 1M
}

// BloomFilterConfig 布隆过滤器配置
type BloomFilterConfig struct {
	Redis redis.RedisConf
	// key 配置
	KeyPrefix         string  // 布隆过滤器key前缀
	ExpectedElements  uint    // 预估元素数量
	FalsePositiveRate float64 // 误判率

	// 启用开关
	Enable         bool `json:",default=true"` // 是否启用布隆过滤器
	EnableAutoSync bool `json:",default=true"` // 是否启用自动同步

	// 同步配置
	Sync BloomSyncConfig `json:",optional"` // 同步配置
}

// BloomSyncConfig 布隆过滤器同步配置
type BloomSyncConfig struct {
	// 查询配置
	QueryPageSize   int           `json:",default=10000"` // 每页查询数量
	QueryCursorSize int           `json:",default=500"`   // 游标缓存大小
	QueryTimeout    time.Duration `json:",default=30s"`   // 查询超时时间
	QueryMaxRetries int           `json:",default=3"`     // 查询最大重试

	// 处理配置
	WorkerCount       int           `json:",default=20"`   // 工作协程数
	BatchSize         int           `json:",default=1000"` // 批量处理大小
	ProcessTimeout    time.Duration `json:",default=10s"`  // 处理超时时间
	ProcessMaxRetries int           `json:",default=3"`    // 处理最大重试
	RetryDelay        time.Duration `json:",default=1s"`   // 重试延迟

	// 同步策略
	SyncMode         string        `json:",default=full,options=full|incremental|hybrid"`
	FullSyncInterval time.Duration `json:",default=24h"`  // 全量同步间隔
	IncrSyncInterval time.Duration `json:",default=5m"`   // 增量同步间隔
	RealtimeSync     bool          `json:",default=true"` // 实时同步开关

	// 性能调优
	MaxConcurrent int `json:",default=50"`   // 最大并发数
	MemoryLimitMB int `json:",default=512"`  // 内存限制(MB)
	RateLimit     int `json:",default=1000"` // 速率限制(条/秒)

	// 监控配置
	EnableMetrics    bool          `json:",default=true"` // 启用监控指标
	MetricsInterval  time.Duration `json:",default=30s"`  // 监控采集间隔
	ProgressInterval time.Duration `json:",default=10s"`  // 进度报告间隔

	// 容错配置
	CheckpointFile   string  `json:",default=data/bloom_checkpoint.json"`
	EnableCheckpoint bool    `json:",default=true"` // 启用断点续传
	ErrorTolerance   float64 `json:",default=0.01"` // 错误容忍率(1%)

	// 分布式配置
	Distributed bool   `json:",default=false"`           // 分布式模式
	InstanceID  string `json:",optional"`                // 实例ID
	LockKey     string `json:",default=bloom:sync:lock"` // 分布式锁key

	// 启动时配置
	SyncOnStart  bool          `json:",default=true"` // 启动时立即同步
	PreloadCache bool          `json:",default=true"` // 预加载缓存
	CacheTTL     time.Duration `json:",default=1h"`   // 缓存TTL
}
