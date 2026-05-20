package svc

import (
	"context"
	"fmt"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/ronincoder666/goim/pkg/cache"
	"github.com/ronincoder666/goim/pkg/utils"
	"github.com/ronincoder666/goim/usersrv/models"
	"github.com/ronincoder666/goim/usersrv/rpc/internal/bloom"
	"github.com/ronincoder666/goim/usersrv/rpc/internal/config"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
	"sync"
	"time"
)

type ServiceContext struct {
	Config config.Config
	// MinIO 客户端
	MinIO *minio.Client
	// 增加 GormDB
	GormDB *gorm.DB
	// 用户数据模型
	UserModel models.UserModel
	// 用户唯一ID生成器
	UserID *utils.SnowFlake
	//验证码长度
	CaptchaLen int `json:",default=6"`
	// 验证码缓存
	Captcha *cache.Captcha
	// 验证码限制
	CaptchaLimit CaptchaLimit

	// 布隆过滤器
	BloomFilter *bloom.BloomFilter

	// 关闭函数
	ShutdownFuncs []func()
	shutdownOnce  sync.Once
	// 上下文和取消函数
	ctx    context.Context
	cancel context.CancelFunc

	// 节点id
	NodeID int64
}

// CaptchaLimit 验证码限制
type CaptchaLimit struct {
	PhoneIp      *utils.Limit
	PhoneAccount *utils.Limit
	EmailIp      *utils.Limit
	EmailAccount *utils.Limit
}

func NewServiceContext(c config.Config) *ServiceContext {
	// 创建上下文和取消函数
	ctx, cancel := context.WithCancel(context.Background())
	svc := &ServiceContext{
		Config: c,
		ctx:    ctx,
		cancel: cancel,
	}

	// 初始化数据库
	if err := svc.initDatabase(); err != nil {
		logx.Errorf("初始化数据库失败: %v", err)
		panic(err)
	}

	// 初始化缓存存储
	utils.InitStore(c.Cache)

	// 初始化MinIO
	if err := svc.initMinIO(); err != nil {
		logx.Errorf("初始化MinIO失败: %v", err)
		panic(err)
	}

	// 初始化验证码和限制
	svc.initCaptcha()

	// 初始化缓存
	utils.InitStore(c.Cache)

	// 初始化用户模型
	svc.initUserModel()

	// 初始化用户ID生成器
	svc.initUserID()

	// 初始化布隆过滤器
	if err := svc.initBloomFilter(); err != nil {
		logx.Errorf("初始化布隆过滤器失败: %v", err)
		// 不panic，允许降级运行
	}

	return svc

}

// initDatabase 初始化数据库
func (s *ServiceContext) initDatabase() error {
	gormDB, err := gorm.Open(mysql.Open(s.Config.Mysql.DataSource), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			TablePrefix:   "",   // 表名前缀
			SingularTable: true, // 使用单数表
		},
		PrepareStmt:            true,
		SkipDefaultTransaction: true,
	})

	if err != nil {
		panic(err)
	}

	// 获取底层连接池
	db, err := gormDB.DB()
	if err != nil {
		return fmt.Errorf("获取数据库连接失败: %w", err)
	}

	// 设置连接池参数
	// SetMaxIdleConns 设置空闲连接池中连接的最大数量
	db.SetMaxIdleConns(s.Config.Mysql.MaxIdle)
	// SetMaxOpenConns 设置打开数据库连接的最大数量。
	db.SetMaxOpenConns(s.Config.Mysql.MaxOpen)
	// SetConnMaxLifetime 设置了连接可复用的最大时间。
	db.SetConnMaxLifetime(s.Config.Mysql.MaxLifetime)
	// SetConnMaxIdleTime 设置连接可复用的最大时间
	db.SetConnMaxIdleTime(time.Minute)

	s.GormDB = gormDB

	// 注册关闭函数
	s.registerShutdownFunc(func() {
		if s.GormDB != nil {
			if sqlDB, err := s.GormDB.DB(); err == nil {
				sqlDB.Close()
			}
		}
	})

	return nil
}

// initMinIO 初始化MinIO
func (s *ServiceContext) initMinIO() error {
	// 验证配置是否正确加载
	if s.Config.MinIO.Endpoint == "" {
		logx.Errorf("MinIO配置未正确加载: %+v", s.Config.MinIO)
		panic("MinIO配置加载失败")
	}

	logx.Infof("MinIO配置: Endpoint=%s, AvatarBucket=%s, DefaultBucket=%s, MaxFileSize=%d, AvatarPath=%s",
		s.Config.MinIO.Endpoint, s.Config.MinIO.AvatarBucket, s.Config.MinIO.DefaultBucket,
		s.Config.Upload.MaxFileSize, s.Config.Upload.AvatarPath)

	// 初始化 MinIO 客户端
	minioClient, err := minio.New(s.Config.MinIO.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(s.Config.MinIO.AccessKey, s.Config.MinIO.SecretKey, ""),
		Secure: s.Config.MinIO.UseSSL,
	})

	if err != nil {
		logx.Errorf("初始化 MinIO 客户端失败: %w", err)
		panic(err)
	}

	// 测试 MinIO 连接
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 检查 MinIO 服务是否可达
	_, err = minioClient.ListBuckets(ctx)
	if err != nil {
		logx.Errorf("无法连接到 MinIO 服务: %w, 请检查 MinIO 服务是否运行在: %s", err, s.Config.MinIO.Endpoint)
		panic(err)
	}

	logx.Infof("MinIO 连接成功: %s", s.Config.MinIO.Endpoint)

	// 检查并创建存储桶
	buckets := []string{s.Config.MinIO.AvatarBucket, s.Config.MinIO.DefaultBucket}
	for _, bucket := range buckets {
		exists, err := minioClient.BucketExists(ctx, bucket)
		if err != nil {
			logx.Errorf("检查存储桶 %s 失败: %v", bucket, err)
			continue
		}
		if !exists {
			// 创建存储桶
			err = minioClient.MakeBucket(ctx, bucket, minio.MakeBucketOptions{})
			if err != nil {
				logx.Errorf("创建存储桶 %s 失败: %v", bucket, err)
			} else {
				logx.Infof("创建存储桶成功: %s", bucket)
			}
		}
	}

	s.MinIO = minioClient

	return nil
}

// initCaptcha 初始化验证码
func (s *ServiceContext) initCaptcha() {
	// 创建验证码缓存
	s.Captcha = cache.NewCaptcha(utils.GetStore())
	s.CaptchaLen = s.Config.CaptchaLen

	// 初始化验证码限制
	s.CaptchaLimit = CaptchaLimit{
		PhoneIp:      utils.NewLimit(s.Config.CaptchaPhoneIpLimit, "captcha", "phone:ip", config.DefaultIpLimit),
		PhoneAccount: utils.NewLimit(s.Config.CaptchaPhoneAccountLimit, "captcha", "phone:account", config.DefaultAccountLimit),
		EmailIp:      utils.NewLimit(s.Config.CaptchaEmailIpLimit, "captcha", "email:ip", config.DefaultIpLimit),
		EmailAccount: utils.NewLimit(s.Config.CaptchaEmailAccountLimit, "captcha", "email:account", config.DefaultAccountLimit),
	}
}

// initUserModel 初始化用户模型
func (s *ServiceContext) initUserModel() {
	// 创建数据库连接
	sqlConn := sqlx.NewMysql(s.Config.Mysql.DataSource)

	// 创建用户数据模型
	s.UserModel = models.NewUserModel(s.GormDB, sqlConn, s.Config.Cache)
}

// initUserID 初始化用户ID生成器
func (s *ServiceContext) initUserID() {
	// 创建唯一ID生成器
	nodeID := utils.GetNodeID(s.Config.Cache, s.Config.Name)
	s.UserID = utils.NewSnowFlake(nodeID)
	s.NodeID = nodeID
}

// initBloomFilter 初始化布隆过滤器
func (s *ServiceContext) initBloomFilter() error {
	bfConfig := s.Config.BloomFilter

	// 检查是否启用布隆过滤器
	if !bfConfig.Enable {
		logx.Info("布隆过滤器未启用（配置关闭）")
		return nil
	}

	// 设置合理的布隆过滤器参数
	if bfConfig.ExpectedElements == 0 {
		bfConfig.ExpectedElements = 1500000 // 150万容量
	}
	if bfConfig.FalsePositiveRate == 0 {
		bfConfig.FalsePositiveRate = 0.01 // 1%错误率
	}

	// 创建布隆过滤器
	bloomFilter, err := bloom.NewBloomFilter(&bfConfig)
	if err != nil {
		// 可以根据实际情况决定是否panic
		// 如果布隆过滤器不是必须的，可以记录日志并继续
		logx.Errorf("初始化布隆过滤器失败: %v", err)
		return fmt.Errorf("创建布隆过滤器失败: %w", err)
	}

	s.BloomFilter = bloomFilter

	// 初始化同步管理器
	//if bfConfig.EnableAutoSync {
	//	// 创建同步管理器配置
	//	syncConfig := bfConfig.Sync
	//	// 调整配置以减少内存使用
	//	if syncConfig.QueryPageSize > 2000 {
	//		syncConfig.QueryPageSize = 1000 // 降低分页大小
	//	}
	//	if syncConfig.BatchSize > 200 {
	//		syncConfig.BatchSize = 100 // 降低批处理大小
	//	}
	//	if syncConfig.WorkerCount > 5 {
	//		syncConfig.WorkerCount = 3 // 减少工作协程
	//	}
	//	if syncConfig.MaxConcurrent > 10 {
	//		syncConfig.MaxConcurrent = 5 // 减少并发数
	//	}
	//	if syncConfig.RateLimit > 2000 {
	//		syncConfig.RateLimit = 1000 // 降低速率限制
	//	}
	//	//// 使用混合模式，减少全量同步频率
	//	//syncConfig.SyncMode = "hybrid"
	//	//syncConfig.FullSyncInterval = 24 * time.Hour // 每天全量同步一次
	//	//syncConfig.IncrSyncInterval = 1 * time.Hour  // 每小时增量同步一次
	//
	//	// 提高处理速度的配置
	//	syncConfig.SyncMode = "full"                // 只使用全量同步，简化逻辑
	//	syncConfig.FullSyncInterval = 6 * time.Hour // 每6小时全量同步一次
	//	syncConfig.WorkerCount = 8                  // 增加工作协程
	//	syncConfig.BatchSize = 100                  // 批处理大小
	//	syncConfig.QueryPageSize = 5000             // 增加每页查询数量
	//	syncConfig.MaxConcurrent = 8                // 增加并发数
	//	syncConfig.RateLimit = 2000                 // 提高速率限制
	//	syncConfig.EnableMetrics = false            // 关闭监控减少开销
	//	syncConfig.EnableCheckpoint = true          // 保持检查点
	//	syncConfig.QueryCursorSize = 10000          // 增加游标大小
	//
	//	s.BloomSyncManager = bloom_sync.NewManager(
	//		s.GormDB,
	//		bloomFilter,
	//		syncConfig,
	//	)
	//
	//	// 延迟启动同步
	//	go func() {
	//		time.Sleep(10 * time.Second) // 等待其他服务稳定
	//		if err := s.BloomSyncManager.Start(s.ctx); err != nil {
	//			logx.Errorf("布隆过滤器同步启动失败: %v", err)
	//		} else {
	//			logx.Info("布隆过滤器同步管理器启动成功")
	//		}
	//	}()
	//
	//	// 注册关闭函数
	//	s.registerShutdownFunc(func() {
	//		if s.BloomSyncManager != nil {
	//			s.BloomSyncManager.Stop()
	//			logx.Info("布隆过滤器同步管理器已停止")
	//		}
	//	})
	//}

	logx.Infof("布隆过滤器初始化成功，容量: %d，错误率: %.4f",
		bfConfig.ExpectedElements, bfConfig.FalsePositiveRate)

	return nil
}

// registerShutdownFunc 注册关闭函数
func (s *ServiceContext) registerShutdownFunc(fn func()) {
	s.ShutdownFuncs = append(s.ShutdownFuncs, fn)
}

// Shutdown 关闭服务上下文
func (s *ServiceContext) Shutdown() {
	s.shutdownOnce.Do(func() {
		// 取消上下文
		if s.cancel != nil {
			s.cancel()
		}

		// 执行所有关闭函数
		for _, fn := range s.ShutdownFuncs {
			fn()
		}

		logx.Info("ServiceContext 已关闭")
	})
}
