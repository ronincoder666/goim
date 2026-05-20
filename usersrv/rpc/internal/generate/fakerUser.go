package generate

import (
	"database/sql"
	"fmt"
	"github.com/manveru/faker"
	"github.com/ronincoder666/goim/pkg/utils"
	"github.com/ronincoder666/goim/usersrv/rpc/internal/svc"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
	"hash/fnv"

	"log"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type User struct {
	Id            int64           `gorm:"column:id;primaryKey;autoIncrement:true" json:"id"`
	Name          sql.NullString  `gorm:"column:name;not null" json:"name"`                       // 用户昵称
	Pwd           sql.NullString  `gorm:"column:pwd;not null" json:"pwd"`                         // 用户密码
	Avatar        sql.NullString  `gorm:"column:avatar;not null" json:"avatar"`                   // 用户头像
	Sex           int64           `gorm:"column:sex;not null" json:"sex"`                         // 0 女，1 男
	Points        int64           `gorm:"column:points;not null" json:"points"`                   // 用户积分
	NowMoney      sql.NullFloat64 `gorm:"column:now_money;not null" json:"now_money"`             // 用户余额
	Phone         string          `gorm:"column:phone;not null" json:"phone"`                     // 用户手机号
	Mail          sql.NullString  `gorm:"column:mail;not null" json:"mail"`                       // 用户邮箱
	Vip           int64           `gorm:"column:vip;not null" json:"vip"`                         // 是否是 vip 0 普通，1 会员
	Secret        sql.NullString  `gorm:"column:secret;not null" json:"secret"`                   // 用来个人敏感信息处理
	LastLoginTime time.Time       `gorm:"column:last_login_time;not null" json:"last_login_time"` // 最后登录时间
	CreateTime    time.Time       `gorm:"column:create_time;not null;" json:"create_time"`        // 创建时间
	UpdateTime    time.Time       `gorm:"column:update_time;not null;" json:"update_time"`        // 更新时间
}

// 全局缓存确保唯一性
var (
	phoneCache sync.Map
	emailCache sync.Map
	phoneCount int64
	emailCount int64
)

// GenerateUserData 生成用户数据
// 并发控制数据生成流程
// 1. 创建Job Channel和Result Channel
// 2. 启动指定数量的Worker协程
// 3. 分配批次任务到Job Channel
// 4. Worker协程并行处理：
// a. 创建Faker实例（每个Worker独立）
// b. 生成批量用户数据
// c. 批量插入数据库（CreateInBatches）
// d. 发送结果到Result Channel
// 5. 主协程收集结果并统计
func GenerateUserData(serviceCtx *svc.ServiceContext, batchSize int, totalCount int, workerCount int) error {
	// 1、创建数据库连接
	db, err := gorm.Open(mysql.Open(serviceCtx.Config.Mysql.DataSource), &gorm.Config{
		SkipDefaultTransaction: true,
		PrepareStmt:            true,
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true, // 使用单数表名, 默认是复数表 所以自动建一个 users 表，这里改为单数表
		},
	})
	if err != nil {
		return fmt.Errorf("数据库连接失败: %w", err)
	}

	// 2、自动迁移表结构  去除自动迁移，新表结构设计不好
	//if err := db.AutoMigrate(&User{}); err != nil {
	//	return fmt.Errorf("表迁移失败: %w", err)
	//}

	// 3、创建任务通道
	var wg sync.WaitGroup
	jobs := make(chan int, workerCount*2) // 并发worker数量
	results := make(chan int, workerCount*2)

	// 4、启动worker
	for w := 1; w <= workerCount; w++ {
		wg.Add(1)
		go worker(w, jobs, results, db, batchSize, &wg, serviceCtx)
	}

	// 5、分发任务
	for i := 0; i < totalCount/batchSize; i++ {
		jobs <- i
	}
	close(jobs)
	// 6、等待所有worker完成
	wg.Wait()
	close(results)

	// 7、统计结果
	processed := 0
	for range results {
		processed++
		if processed%10 == 0 {
			log.Printf("已处理 %d 批数据", processed)
		}
	}

	log.Printf("数据生成完成，共生成 %d 条用户数据", processed*batchSize)
	return nil
}

// worker 工作线程
func worker(id int, jobs <-chan int, results chan<- int, db *gorm.DB, batchSize int, wg *sync.WaitGroup, serviceCtx *svc.ServiceContext) {
	defer wg.Done()
	fake, err := faker.New("zh-CN")
	if err != nil {
		log.Printf("Worker %d: 创建faker实例失败: %v", id, err)
		return
	}

	for job := range jobs {
		var users []User

		for i := 0; i < batchSize; i++ {
			id := serviceCtx.UserID.GetSnowflakeId()
			user := User{
				Name:          utils.AnyToNullString(fake.Name()),
				Mail:          utils.AnyToNullString(generateUniqueEmail(fake.Name(), id)),
				Phone:         generateUniquePhone(id),
				Pwd:           utils.AnyToNullString("123456"),
				Avatar:        utils.AnyToNullString("http://localhost:9000/user-avatars/avatars/avatar_1764862875.jpg"),
				Sex:           1,
				Points:        0,
				NowMoney:      utils.AnyToNullFloat64(0.00),
				Vip:           0,
				Secret:        utils.AnyToNullString("$1$WWkqM7NY"),
				LastLoginTime: time.Date(1000, 1, 1, 0, 0, 0, 0, time.UTC),
				CreateTime:    time.Now(),
				UpdateTime:    time.Now(),
			}
			users = append(users, user)
		}

		// 批量插入
		if err := db.CreateInBatches(users, 1000).Error; err != nil {
			log.Printf("Worker %d: 第 %d 批插入失败: %v", id, job, err)
		} else {
			log.Printf("Worker %d: 成功生成 %d 条用户数据", id, len(users))
		}

		//if job%100 == 0 {
		//	log.Printf("Worker %d: Generated %d users", id, (job+1)*batchSize)
		//}
		results <- job
	}
}

// 生成唯一邮箱（带缓存检查）
// 邮箱生成策略
// 算法：用户名 + 哈希值 + ID + 重试数 + 时间戳 + @qq.com
// 保证：Fnv32a哈希 + 缓存检查 + 重试机制
func generateUniqueEmail(username string, id int64) string {
	maxRetries := 10
	for retry := 0; retry < maxRetries; retry++ {
		// 生成邮箱
		email := generateEmail(username, id, retry)

		// 检查是否已存在
		if _, exists := emailCache.Load(email); !exists {
			// 存储到缓存
			emailCache.Store(email, true)
			atomic.AddInt64(&emailCount, 1)
			return email
		}
	}

	// 如果多次尝试都失败，使用更复杂的方法
	uniqueEmail := fmt.Sprintf("user%d%d%d@qq.com",
		id,
		time.Now().UnixNano()%10000,
		atomic.AddInt64(&emailCount, 1)%10000)
	emailCache.Store(uniqueEmail, true)
	return uniqueEmail
}

// 生成唯一手机号（带缓存检查）
// 手机号生成策略
// 算法：前缀(130-199) + 基于ID的哈希值(8位)
// 保证：sync.Map缓存 + 原子计数器 + 时间戳
func generateUniquePhone(id int64) string {
	maxRetries := 10
	for retry := 0; retry < maxRetries; retry++ {
		// 生成手机号
		phone := generatePhoneNumber(id, retry)

		// 检查是否已存在
		if _, exists := phoneCache.Load(phone); !exists {
			// 存储到缓存
			phoneCache.Store(phone, true)
			atomic.AddInt64(&phoneCount, 1)
			return phone
		}
	}

	// 如果多次尝试都失败，使用更复杂的方法
	// 使用时间戳确保唯一性
	timestamp := time.Now().UnixNano() % 1000000000
	uniquePhone := fmt.Sprintf("189%08d", timestamp%100000000)
	phoneCache.Store(uniquePhone, true)
	return uniquePhone
}

// 邮箱生成函数：基于ID和用户名
// 1. 清理用户名（去特殊字符）
// 2. 使用FNV哈希算法
// 3. 组合ID、重试数、时间戳
// 4. 使用@qq.com后缀
func generateEmail(username string, id int64, retry int) string {
	// 使用ID和用户名的组合来确保唯一性
	hash := fnv.New32a()
	hash.Write([]byte(username))
	hashValue := hash.Sum32()

	// 添加重试计数和时间戳来确保唯一性
	timestamp := time.Now().UnixNano() % 10000

	// 生成唯一邮箱：用户名+哈希值+ID+重试次数+时间戳+域名
	// 这样可以确保千万级数据不重复
	email := fmt.Sprintf("%s%d%d%d%d@qq.com",
		cleanUsername(username),
		hashValue%10000,
		id%10000,
		retry,
		timestamp)
	return email
}

// 手机号生成函数：基于ID和模式
// 1. 从预定义前缀数组中选择（130-199）
// 2. 使用ID和质数进行哈希计算
// 3. 加入时间戳增加随机性
// 4. 格式化为11位标准手机号
func generatePhoneNumber(id int64, retry int) string {
	// 中国手机号规则：1开头，第二位3-9，后面9位随机
	// 使用ID来生成可重复的手机号模式

	// 固定前三位：130, 131, 132, ..., 139, 150, 151, ..., 199
	prefixes := []string{
		"130", "131", "132", "133", "134", "135", "136", "137", "138", "139",
		"150", "151", "152", "153", "155", "156", "157", "158", "159",
		"166", "170", "171", "172", "173", "174", "175", "176", "177", "178", "179",
		"180", "181", "182", "183", "184", "185", "186", "187", "188", "189", "190",
		"191", "192", "193", "194", "195", "196", "197", "198", "199",
	}

	// 确保ID为正数
	absId := id
	if absId < 0 {
		absId = -absId
	}

	// 如果ID为0，设置为一个默认值
	if absId == 0 {
		absId = 1
	}

	// 使用ID来选择前缀和生成后8位
	prefixIndex := int((absId + int64(retry)) % int64(len(prefixes)))
	prefix := prefixes[prefixIndex]

	// 生成后8位，使用ID的变换确保唯一性
	// 使用质数乘法来分散数字
	prime1 := int64(100000007)
	prime2 := int64(1000000009)
	prime3 := int64(1000003) // 另一个质数用于重试

	// 加入重试次数和时间戳来增加唯一性
	timestamp := time.Now().UnixNano() % 1000
	suffixNum := (absId*prime1 + int64(retry)*prime3 + timestamp) % 100000000

	// 如果suffixNum小于10000000，加上一个偏移
	if suffixNum < 10000000 {
		suffixNum = (suffixNum + prime2) % 100000000
	}

	// 格式化为8位字符串，不足补0
	suffix := fmt.Sprintf("%08d", suffixNum)

	// 确保总长度是11位
	phone := prefix + suffix[:8]
	return phone
}

// 清理用户名，移除空格和特殊字符
func cleanUsername(username string) string {
	// 只保留字母和数字
	var result []rune
	for _, r := range username {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			result = append(result, r)
		}
	}
	if len(result) == 0 {
		// 如果用户名全部被清理掉，则使用默认值
		result = []rune{'u', 's', 'e', 'r'}
	}
	// 截取前10个字符
	if len(result) > 10 {
		result = result[:10]
	}
	// 替换 user 为空字符串
	result = []rune(fmt.Sprintf("%s", strings.ReplaceAll(string(result), "user", "")))
	return string(result)
}
