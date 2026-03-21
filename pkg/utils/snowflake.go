package utils

import (
	"fmt"
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/kv"
	"math/rand"
	"runtime"
	"sync"
	"time"
)

/*
 * twitter雪花算法golang实现,生成唯一趋势自增id
 * 保留位:63位
 * 毫秒时间戳:[62-20]43位,时间范围[1970-01-01 00:00:00.000,2248-09-26 15:10:22.207]
 * 机器id:[19-12]8位,十进制范围[0,255]
 * 序列号:[11-0]12位,十进制范围[0,4095]
 */
// epoch 雪花算法起始时间戳(毫秒级)：2020-01-01 00:00:00，有效期69年
const epoch = int64(1609430400)

// SnowFlake 雪花算法结构体，用于生成分布式唯一ID
type SnowFlake struct {
	machineID   int64      // 机器ID 占 8 位,十进制范围是[0,255]
	sequenceNum int64      // 序列号占 12 位,十进制范围是[0,4095]
	lastTime    int64      // 上次生成ID的时间戳 (毫秒级)
	_lock       sync.Mutex // 互斥锁，保证并发安全
}

// GetNodeID 获取分布式节点ID
// 参数:
//   - cache: 缓存集群配置，用于分布式环境下的节点ID分配
//   - svrName: 服务名称，用于区分不同服务
//
// 返回值: 分配的节点ID，范围[0,1023]
func GetNodeID(cache cache.ClusterConf, svrName string) int64 {
	key := fmt.Sprintf("node:id:%s", svrName)
	// 使用 Redis 原子操作获取自增ID
	nodeIdS, err := kv.NewStore(cache).Incr(key)
	if err != nil {
		// 如果缓存操作失败，使用随机数作为备选方案
		nodeIdS = rand.NewSource(time.Now().UnixNano()).Int63()
	}
	// 取模
	return nodeIdS % 1024
}

// NewSnowFlake 创建新的雪花算法实例
// 参数:
//   - mId: 机器ID，范围[0,255]
//
// 返回值: 雪花算法实例指针
func NewSnowFlake(mId int64) *SnowFlake {
	sf := SnowFlake{
		// 初始化最后时间戳为当前时间
		lastTime: time.Now().UnixNano() / 1000000,
	}
	// 设置机器ID
	sf.SetMachineId(mId)
	return &sf
}

// lock 获取互斥锁，保证线程安全
func (c *SnowFlake) lock() {
	c._lock.Lock()
}

// unLock 释放互斥锁
func (c *SnowFlake) unLock() {
	c._lock.Unlock()
}

// getCurMilliSecond 获取当前时间的毫秒时间戳
func (c *SnowFlake) getCurMilliSecond() int64 {
	// 获取当前时间的毫秒时间戳
	return time.Now().UnixNano() / 1000000
}

// SetMachineId 设置机器ID
// 参数:
//   - mId: 机器ID，范围[0,255]，超出范围会自动截取
//
// 说明: 机器ID会左移12位，为序列号预留空间
func (c *SnowFlake) SetMachineId(mId int64) {
	// 保留8位，确保机器ID在有效范围内
	mId = mId & 0xFF
	// 左移12位，为12位序列号预留空间
	mId <<= 12
	// 设置机器ID
	c.machineID = mId
}

// GetMachineId 获取机器ID
// 返回值: 机器ID，范围[0,255]
func (c *SnowFlake) GetMachineId() int64 {
	mId := c.machineID
	// 右移12位，还原机器ID
	mId >>= 12
	// 返回机器ID
	return mId | 0xFF
}

// ParseId 解析雪花算法生成的ID
// 参数:
//   - id: 雪花算法生成的64位ID
//
// 返回值:
//   - milliSecond: 时间戳部分（毫秒）
//   - mId: 机器ID部分
//   - sn: 序列号部分
func (c *SnowFlake) ParseId(id int64) (milliSecond, mId, sn int64) {
	// 获取低12位序列号（0-11位）
	sn = id & 0xFFF
	// 右移12位
	id >>= 12
	// 获取接下来的8位机器ID（12-19位）
	mId = id & 0xFF
	// 右移8位
	id >>= 8
	// 获取剩余的43位时间戳（20-62位）
	milliSecond = id & 0x7FFFFFFFFFF
	return
}

// MilliSecondToTime 将毫秒时间戳转换为 time.Time 对象
// 参数:
//   - milliSecond: 毫秒级时间戳
//
// 返回值: 对应的time.Time对象
func (c *SnowFlake) MilliSecondToTime(milliSecond int64) (t time.Time) {
	return time.Unix(milliSecond/1000, milliSecond%1000*1000000)
}

// MillisecondToTimeTz 将毫秒时间戳转换为ISO8601格式的UTC时间字符串
// 参数:
//   - ts: 毫秒级时间戳
//
// 返回值: "20060102T150405.999Z"格式的时间字符串
func (c *SnowFlake) MillisecondToTimeTz(ts int64) string {
	tm := c.MilliSecondToTime(ts)
	return tm.UTC().Format("20060102T150405.999Z")
}

// MillisecondToTimeDb 将毫秒时间戳转换为数据库友好的时间格式字符串
// 参数:
//   - ts: 毫秒级时间戳
//
// 返回值: "2006-01-02 15:04:05.999"格式的时间字符串
func (c *SnowFlake) MillisecondToTimeDb(ts int64) string {
	tm := c.MilliSecondToTime(ts)
	return tm.UTC().Format("2006-01-02 15:04:05.999")
}

// GetSnowflakeId 生成雪花算法唯一ID
// 返回值: 64位唯一ID
// 说明: 该方法线程安全，支持高并发环境
func (c *SnowFlake) GetSnowflakeId() (id int64) {
	curTime := c.getCurMilliSecond()
	var sn int64
	// 加锁保证线程安全
	c.lock()
	// 判断是否在同一毫秒内
	if curTime == c.lastTime {
		// 序列号自增
		c.sequenceNum++
		// 序列号占 12 位, 范围 [0,4095]，超过最大值需要等待下一毫秒
		if c.sequenceNum > 4095 {
			// 序列号溢出，等待时间变化
			for {
				// 让出当前线程，等待时间变化
				runtime.Gosched()
				curTime = c.getCurMilliSecond()
				if curTime != c.lastTime {
					break
				}
			}
			// 重置序列号
			c.sequenceNum = 0
		}
	} else {
		// 重置序列号
		c.sequenceNum = 0
	}

	sn = c.sequenceNum
	c.lastTime = curTime
	// 释放锁
	c.unLock()
	// 计算相对时间戳（从epoch开始） 机器ID占用 8 位空间,序列号占用 12 位空间,所以左移 20 位
	rightBinValue := (curTime - epoch) & 0x7FFFFFFFFFF
	// 左移20位，为机器ID和序列号预留空间
	rightBinValue <<= 20
	// 组合时间戳、机器ID和序列号
	id = rightBinValue | c.machineID | sn
	return id
}
