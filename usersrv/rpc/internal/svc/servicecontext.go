package svc

import (
	"context"
	"fmt"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/ronincoder666/goim/pkg/cache"
	"github.com/ronincoder666/goim/pkg/utils"
	"github.com/ronincoder666/goim/usersrv/models"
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
