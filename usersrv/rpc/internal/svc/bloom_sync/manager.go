package bloom_sync

import (
	"context"
	"fmt"
	"github.com/ronincoder666/goim/usersrv/rpc/internal/bloom"
	"github.com/ronincoder666/goim/usersrv/rpc/internal/config"
	"golang.org/x/time/rate"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

// RateLimiter 自定义限流器
type RateLimiter struct {
	limiter *rate.Limiter
}

func NewRateLimiter(rateLimit int) *RateLimiter {
	// rate.Every 创建一个间隔，例如每秒 rateLimit 个令牌
	limit := rate.Limit(rateLimit)
	if limit <= 0 {
		limit = 500 // 默认值
	}
	return &RateLimiter{
		limiter: rate.NewLimiter(limit, rateLimit),
	}
}

func (rl *RateLimiter) Take() {
	rl.limiter.Wait(context.Background())
}

func (rl *RateLimiter) Allow() bool {
	return rl.limiter.Allow()
}

// LRUCache 自定义 LRU 缓存 - 优化内存使用
type LRUCache struct {
	mu sync.RWMutex // 读写锁s
	//cache map[string]interface{}
	cache map[string]struct{} // 使用空结构体减少内存
	keys  []string            // 访问顺序
	size  int                 // 缓存大小
}

func NewLRUCache(size int) *LRUCache {
	if size > 10000 {
		size = 10000 // 限制最大缓存大小
	}
	return &LRUCache{
		//cache: make(map[string]interface{}),
		cache: make(map[string]struct{}),
		keys:  make([]string, 0, size),
		size:  size,
	}
}

func (lc *LRUCache) Set(key string, value interface{}) {
	lc.mu.Lock()
	defer lc.mu.Unlock()

	// 如果 key 已存在，更新并移到最前面
	if _, exists := lc.cache[key]; exists {
		// lc.cache[key] = value
		// 移到最前面
		for i, k := range lc.keys {
			if k == key {
				lc.keys = append(lc.keys[:i], lc.keys[i+1:]...)
				lc.keys = append([]string{key}, lc.keys...)
				break
			}
		}
		return
	}

	// 如果缓存已满，移除最久未使用的
	if len(lc.keys) >= lc.size {
		oldest := lc.keys[len(lc.keys)-1]
		delete(lc.cache, oldest)
		lc.keys = lc.keys[:len(lc.keys)-1]
	}

	// 添加新 key 到最前面
	// lc.cache[key] = value
	lc.cache[key] = struct{}{}
	lc.keys = append([]string{key}, lc.keys...)
}

func (lc *LRUCache) Get(key string) (interface{}, bool) {
	lc.mu.RLock()
	value, exists := lc.cache[key]
	lc.mu.RUnlock()

	if exists {
		// 移到最前面
		lc.mu.Lock()
		for i, k := range lc.keys {
			if k == key {
				lc.keys = append(lc.keys[:i], lc.keys[i+1:]...)
				lc.keys = append([]string{key}, lc.keys...)
				break
			}
		}
		lc.mu.Unlock()
	}

	return value, exists
}

func (lc *LRUCache) Delete(key string) {
	lc.mu.Lock()
	defer lc.mu.Unlock()

	delete(lc.cache, key)
	for i, k := range lc.keys {
		if k == key {
			lc.keys = append(lc.keys[:i], lc.keys[i+1:]...)
			break
		}
	}
}

func (lc *LRUCache) Size() int {
	lc.mu.RLock()
	defer lc.mu.RUnlock()
	return len(lc.cache)
}

func (lc *LRUCache) Clear() {
	lc.mu.Lock()
	defer lc.mu.Unlock()

	// lc.cache = make(map[string]interface{})
	lc.cache = make(map[string]struct{})
	lc.keys = make([]string, 0, lc.size)
}

// Manager 布隆过滤器同步管理器
type Manager struct {
	// 基础设施
	db          *gorm.DB               // 数据库连接
	bloomFilter *bloom.BloomFilter     // 布隆过滤器实例
	config      config.BloomSyncConfig // 配置

	// 状态管理
	mu        sync.RWMutex   // 读写锁
	status    Status         // 运行状态
	startTime time.Time      // 启动时间
	stopChan  chan struct{}  // 停止通道
	wg        sync.WaitGroup // 等待组

	// 工作组件
	fullSyncer *FullSyncer        // 全量同步器
	incrSyncer *IncrementalSyncer // 增量同步器
	checker    *HealthChecker     // 健康检查器
	stats      *Statistics        // 统计收集器
	checkpoint *Checkpoint        // 检查点管理器

	// 资源控制
	limiter   *RateLimiter  // 限流器
	semaphore chan struct{} // 信号量

	// 缓存
	emailCache *LRUCache // 邮箱LRU缓存
	phoneCache *LRUCache // 手机号LRU缓存
}

// Status 同步状态
type Status struct {
	Running      bool      `json:"running"`
	Mode         string    `json:"mode"`  // full/incremental/hybrid
	Phase        string    `json:"phase"` // 当前阶段
	StartedAt    time.Time `json:"started_at"`
	LastSyncAt   time.Time `json:"last_sync_at"`
	NextSyncAt   time.Time `json:"next_sync_at"`
	ErrorCount   int64     `json:"error_count"`
	WarningCount int64     `json:"warning_count"`
}

// NewManager 创建同步管理器
func NewManager(db *gorm.DB, bloomFilter *bloom.BloomFilter, config config.BloomSyncConfig) *Manager {
	// 提高并发限制，加快处理速度
	if config.WorkerCount <= 0 {
		config.WorkerCount = 8 // 从3增加到8
	}
	if config.BatchSize <= 0 {
		config.BatchSize = 100 // 保持100
	}
	if config.QueryPageSize <= 0 {
		config.QueryPageSize = 5000 // 从1000增加到5000
	}
	if config.MaxConcurrent <= 0 {
		config.MaxConcurrent = 8 // 从5增加到8
	}
	if config.RateLimit <= 0 {
		config.RateLimit = 2000 // 从1000增加到2000
	}

	mgr := &Manager{
		db:          db,
		bloomFilter: bloomFilter,
		config:      config,
		status: Status{
			Mode: config.SyncMode,
		},
		stopChan:  make(chan struct{}),
		limiter:   NewRateLimiter(config.RateLimit),
		semaphore: make(chan struct{}, config.MaxConcurrent),
	}

	// 初始化缓存
	mgr.emailCache = NewLRUCache(config.QueryCursorSize * 10)
	mgr.phoneCache = NewLRUCache(config.QueryCursorSize * 10)

	// 初始化组件
	mgr.fullSyncer = NewFullSyncer(mgr)
	mgr.incrSyncer = NewIncrementalSyncer(mgr)
	mgr.checker = NewHealthChecker(mgr)
	mgr.stats = NewStatistics(mgr)
	mgr.checkpoint = NewCheckpoint(config.CheckpointFile)

	return mgr
}

// Start 启动同步管理器
// 主要职责：初始化同步系统，根据配置模式启动对应的同步流程
func (m *Manager) Start(ctx context.Context) error {
	m.mu.Lock()
	// 1. 检查运行状态，避免重复启动
	if m.status.Running {
		m.mu.Unlock()
		return fmt.Errorf("同步管理器已在运行")
	}
	// 2. 初始化状态和启动时间
	m.status.Running = true
	m.status.StartedAt = time.Now()
	m.status.Phase = "initializing"
	m.startTime = time.Now()
	m.mu.Unlock()

	logx.Info("布隆过滤器同步管理器启动（内存优化版）")

	// 3. 加载检查点恢复进度
	if m.config.EnableCheckpoint {
		if err := m.checkpoint.Load(); err != nil {
			logx.Errorf("加载检查点失败: %v", err)
		}
	}

	// 4. 启动监控协程（内存、指标）
	m.startMonitor(ctx)
	// 启动内存监控
	go m.memoryMonitor(ctx)

	// 5. 根据sync_mode启动对应同步模式
	switch m.config.SyncMode {
	case "full":
		m.wg.Add(1)
		go m.fullSyncLoop(ctx)
	case "incremental":
		m.wg.Add(1)
		go m.incrementalSyncLoop(ctx)
	case "hybrid":
		//m.wg.Add(2)
		//go m.fullSyncLoop(ctx)
		//go m.incrementalSyncLoop(ctx)
		m.wg.Add(1)
		go m.hybridSyncLoop(ctx) // 改为新的混合循环
	}

	// 6. 启动健康检查（降低频率）
	if m.config.EnableMetrics {
		m.wg.Add(1)
		go m.healthCheckLoop(ctx)
	}

	// 7. 等待停止信号
	go func() {
		<-ctx.Done()
		m.Stop()
	}()

	return nil
}

// Stop 停止同步管理器
func (m *Manager) Stop() {
	m.mu.Lock()
	if !m.status.Running {
		m.mu.Unlock()
		return
	}

	close(m.stopChan)
	m.status.Running = false
	m.mu.Unlock()

	// 等待所有协程完成
	m.wg.Wait()

	// 保存检查点
	if m.config.EnableCheckpoint {
		if err := m.checkpoint.Save(); err != nil {
			logx.Errorf("保存检查点失败: %v", err)
		}
	}

	logx.Info("布隆过滤器同步管理器已停止")
}

// fullSyncLoop 全量同步循环
// 主要职责：定时执行全量数据同步
func (m *Manager) fullSyncLoop(ctx context.Context) {
	defer m.wg.Done()
	// 1. 创建定时器，按FullSyncInterval执行
	ticker := time.NewTicker(m.config.FullSyncInterval)
	defer ticker.Stop()

	// 2. 立即执行一次全量同步
	if err := m.fullSyncer.Sync(ctx); err != nil {
		logx.Errorf("全量同步失败: %v", err)
		atomic.AddInt64(&m.status.ErrorCount, 1)
	}

	// 3. 循环等待定时器触发
	for {
		select {
		case <-ticker.C:
			m.mu.Lock()
			m.status.Phase = "full_sync"
			m.mu.Unlock()

			if err := m.fullSyncer.Sync(ctx); err != nil {
				// 4. 错误计数和日志记录
				logx.Errorf("全量同步失败: %v", err)
				atomic.AddInt64(&m.status.ErrorCount, 1)
			}

			m.mu.Lock()
			// 5. 更新状态（phase, last_sync, next_sync）
			m.status.LastSyncAt = time.Now()
			m.status.NextSyncAt = time.Now().Add(m.config.FullSyncInterval)
			m.status.Phase = "idle"
			m.mu.Unlock()

		case <-m.stopChan:
			return
		case <-ctx.Done():
			return
		}
	}
}

// incrementalSyncLoop 增量同步循环
// 主要职责：定时执行增量数据同步
func (m *Manager) incrementalSyncLoop(ctx context.Context) {
	defer m.wg.Done()
	// 1. 创建定时器，按IncrSyncInterval执行
	ticker := time.NewTicker(m.config.IncrSyncInterval)
	defer ticker.Stop()
	// 2. 循环等待定时器触发
	for {
		select {
		case <-ticker.C:
			m.mu.Lock()
			m.status.Phase = "incremental_sync"
			m.mu.Unlock()

			if err := m.incrSyncer.Sync(ctx); err != nil {
				// 3. 错误计数和日志记录
				logx.Errorf("增量同步失败: %v", err)
				atomic.AddInt64(&m.status.ErrorCount, 1)
			}

		case <-m.stopChan:
			return
		case <-ctx.Done():
			return
		}
	}
}

// healthCheckLoop 健康检查循环
func (m *Manager) healthCheckLoop(ctx context.Context) {
	defer m.wg.Done()

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			health := m.checker.Check()
			if !health.Healthy {
				logx.Errorf("健康检查失败: %s", health.Message)
				atomic.AddInt64(&m.status.WarningCount, 1)
			}

		case <-m.stopChan:
			return
		case <-ctx.Done():
			return
		}
	}
}

// startMonitor 启动监控
func (m *Manager) startMonitor(ctx context.Context) {
	if !m.config.EnableMetrics {
		return
	}

	go func() {
		ticker := time.NewTicker(m.config.MetricsInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				stats := m.stats.Collect()
				m.emitMetrics(stats)

			case <-m.stopChan:
				return
			case <-ctx.Done():
				return
			}
		}
	}()
}

// memoryMonitor 内存监控
// 主要职责：监控内存使用，防止OOM
// 阈值：超过500MB时触发清理
// 清理策略：
// 1. 清空邮箱缓存
// 2. 清空手机号缓存
// 3. 手动触发GC
func (m *Manager) memoryMonitor(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			var memStats runtime.MemStats
			runtime.ReadMemStats(&memStats)

			allocMB := float64(memStats.Alloc) / 1024 / 1024
			if allocMB > 500 { // 如果内存超过500MB
				logx.Errorf("内存使用较高: %.2fMB，清理缓存并触发GC", allocMB)
				m.emailCache.Clear()
				m.phoneCache.Clear()
				runtime.GC()
			}
		case <-m.stopChan:
			return
		case <-ctx.Done():
			return
		}
	}
}

// hybridSyncLoop 混合同步循环
func (m *Manager) hybridSyncLoop(ctx context.Context) {
	defer m.wg.Done()

	// 先执行一次全量同步
	m.mu.Lock()
	m.status.Phase = "full_sync"
	m.mu.Unlock()

	if err := m.fullSyncer.Sync(ctx); err != nil {
		logx.Errorf("首次全量同步失败: %v", err)
		atomic.AddInt64(&m.status.ErrorCount, 1)
	}

	// 清理缓存
	m.emailCache.Clear()
	m.phoneCache.Clear()
	runtime.GC()

	// 然后切换到增量同步
	m.mu.Lock()
	m.status.Phase = "incremental_sync"
	m.status.LastSyncAt = time.Now()
	m.status.NextSyncAt = time.Now().Add(m.config.IncrSyncInterval)
	m.mu.Unlock()

	ticker := time.NewTicker(m.config.IncrSyncInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			// 清理缓存
			m.emailCache.Clear()
			m.phoneCache.Clear()

			m.mu.Lock()
			m.status.Phase = "incremental_sync"
			m.mu.Unlock()

			if err := m.incrSyncer.Sync(ctx); err != nil {
				logx.Errorf("增量同步失败: %v", err)
				atomic.AddInt64(&m.status.ErrorCount, 1)
			}

			m.mu.Lock()
			m.status.LastSyncAt = time.Now()
			m.status.NextSyncAt = time.Now().Add(m.config.IncrSyncInterval)
			m.status.Phase = "idle"
			m.mu.Unlock()

			// 再次清理缓存
			m.emailCache.Clear()
			m.phoneCache.Clear()
			runtime.GC()

		case <-m.stopChan:
			return
		case <-ctx.Done():
			return
		}
	}
}

// emitMetrics 发射监控指标
func (m *Manager) emitMetrics(stats Stats) {
	// 这里可以集成Prometheus、StatsD等监控系统
	logx.Infof("监控指标 - 处理速率: %.2f条/秒, 成功率: %.2f%%, 内存使用: %.2fMB",
		stats.ProcessingRate,
		stats.SuccessRate*100,
		float64(stats.MemoryUsage)/1024/1024)
}

// GetStatus 获取当前状态
func (m *Manager) GetStatus() Status {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.status
}

// ForceSync 强制同步
func (m *Manager) ForceSync(ctx context.Context) error {
	m.mu.Lock()
	m.status.Phase = "force_sync"
	m.mu.Unlock()

	defer func() {
		m.mu.Lock()
		m.status.Phase = "idle"
		m.mu.Unlock()
	}()

	return m.fullSyncer.Sync(ctx)
}
