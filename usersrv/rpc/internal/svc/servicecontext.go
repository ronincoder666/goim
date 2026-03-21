package svc

import (
	"github.com/ronincoder666/goim/pkg/cache"
	"github.com/ronincoder666/goim/pkg/utils"
	"github.com/ronincoder666/goim/usersrv/models"
	"github.com/ronincoder666/goim/usersrv/rpc/internal/config"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
	"time"
)

type ServiceContext struct {
	Config config.Config

	// 增加gorm.DB实例
	GormDB *gorm.DB

	// 用户数据模型
	UserModel models.UserModel

	// 用户唯一ID生成器
	UserID *utils.SnowFlake

	// 验证码长度
	CaptchaLen int `json:",default=6"`

	// 验证码缓存
	Captcha *cache.Captcha

	// 验证码限制
	CaptchaLimit CaptchaLimit
}

// CaptchaLimit 验证码限制
type CaptchaLimit struct {
	PhoneIp      *utils.Limit
	PhoneAccount *utils.Limit
	EmailIp      *utils.Limit
	EmailAccount *utils.Limit
}

func NewServiceContext(c config.Config) *ServiceContext {

	gormDB, err := gorm.Open(mysql.Open(c.Mysql.DataSource), &gorm.Config{
		// 这里可以添加一些gorm的配置
		NamingStrategy: schema.NamingStrategy{
			TablePrefix:   "",
			SingularTable: true, // 禁止表名复数化
		},
	})

	if err != nil {
		panic("failed to connect database: " + err.Error())
	}
	db, err := gormDB.DB()
	if err != nil {
		panic("failed to get generic database object: " + err.Error())
	}
	// 设置最大空闲连接数
	db.SetMaxIdleConns(64)

	// 设置最大打开连接数
	db.SetMaxOpenConns(64)

	// 设置连接可复用的最大时间
	db.SetConnMaxIdleTime(time.Minute)

	// 设置连接存活的最大时间
	db.SetConnMaxLifetime(time.Minute)

	// 创建数据库连接
	sqlConn := sqlx.NewMysql(c.Mysql.DataSource)

	// 创建唯一ID生成器
	nodeID := utils.GetNodeID(c.Cache, c.Name)
	UserID := utils.NewSnowFlake(nodeID)

	// 初始化缓存
	utils.InitStore(c.Cache)

	// 初始化验证码限制
	cl := CaptchaLimit{
		PhoneIp:      utils.NewLimit(c.CaptchaPhoneIpLimit, "captcha", "phone:ip", config.DefaultIpLimit),
		PhoneAccount: utils.NewLimit(c.CaptchaPhoneAccountLimit, "captcha", "phone:account", config.DefaultAccountLimit),
		EmailIp:      utils.NewLimit(c.CaptchaEmailIpLimit, "captcha", "email:ip", config.DefaultIpLimit),
		EmailAccount: utils.NewLimit(c.CaptchaEmailAccountLimit, "captcha", "email:account", config.DefaultAccountLimit),
	}

	return &ServiceContext{
		Config:       c,
		GormDB:       gormDB,
		UserID:       UserID,
		Captcha:      cache.NewCaptcha(utils.GetStore()),
		CaptchaLen:   c.CaptchaLen,
		CaptchaLimit: cl,
		UserModel:    models.NewUserModel(gormDB, sqlConn, c.Cache),
	}
}
