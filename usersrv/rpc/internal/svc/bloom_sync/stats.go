package bloom_sync

import (
	"fmt"
	"github.com/zeromicro/go-zero/core/logx"
	"runtime"
	"strings"
	"sync/atomic"
	"time"

	"github.com/shirou/gopsutil/v3/mem"
)

// Statistics 统计收集器
type Statistics struct {
	mgr            *Manager
	lastCollect    time.Time
	totalBatches   int64
	totalItems     int64
	totalSuccess   int64
	totalFailed    int64
	totalSkipped   int64
	totalProcessed int64
	totalDuration  time.Duration
}

// NewStatistics 创建统计收集器
func NewStatistics(mgr *Manager) *Statistics {
	return &Statistics{
		mgr:         mgr,
		lastCollect: time.Now(),
	}
}

// Stats 统计信息
type Stats struct {
	// 基础信息
	InstanceID   string `json:"instance_id"`
	RunningTime  string `json:"running_time"`
	SyncMode     string `json:"sync_mode"`
	CurrentPhase string `json:"current_phase"`

	// 性能指标
	ProcessingRate float64 `json:"processing_rate"` // 条/秒
	SuccessRate    float64 `json:"success_rate"`    // 成功率
	ErrorRate      float64 `json:"error_rate"`      // 错误率
	CacheHitRate   float64 `json:"cache_hit_rate"`  // 缓存命中率

	// 资源使用
	MemoryUsage   uint64  `json:"memory_usage"`   // 内存使用(字节)
	MemoryPercent float64 `json:"memory_percent"` // 内存使用百分比
	CPUPercent    float64 `json:"cpu_percent"`    // CPU使用百分比
	GoroutineNum  int     `json:"goroutine_num"`  // Goroutine数量

	// 业务指标
	TotalProcessed int64 `json:"total_processed"`
	TotalSuccess   int64 `json:"total_success"`
	TotalFailed    int64 `json:"total_failed"`
	TotalSkipped   int64 `json:"total_skipped"`
	CurrentQueue   int   `json:"current_queue"`  // 当前队列大小
	MaxConcurrent  int   `json:"max_concurrent"` // 最大并发数
	ActiveWorkers  int   `json:"active_workers"` // 活跃工作协程
	// 缓存信息
	EmailCacheSize int `json:"email_cache_size"`
	PhoneCacheSize int `json:"phone_cache_size"`
	// 时间指标
	LastSyncTime  time.Time `json:"last_sync_time"`
	NextSyncTime  time.Time `json:"next_sync_time"`
	AvgBatchTime  float64   `json:"avg_batch_time"` // 平均批次处理时间(秒)
	TotalDuration string    `json:"total_duration"` // 总运行时间
}

// Collect 收集统计信息
// 主要职责：收集系统运行时各项指标
// 收集指标：
// 1. 性能指标（处理速率、成功率）
// 2. 资源使用（内存、goroutine数）
// 3. 业务指标（处理数量、缓存命中率）
// 4. 时间指标（运行时间、同步间隔）
func (s *Statistics) Collect() Stats {
	now := time.Now()

	// 获取系统信息
	vmStat, err := mem.VirtualMemory()
	var memoryUsage uint64
	var memoryPercent float64

	if err != nil {
		// 如果gopsutil失败，使用runtime.MemStats
		var memStats runtime.MemStats
		runtime.ReadMemStats(&memStats)
		memoryUsage = memStats.Alloc
		if memStats.Sys > 0 {
			memoryPercent = float64(memStats.Alloc) / float64(memStats.Sys) * 100
		}
		logx.Debugf("使用runtime.MemStats获取内存: %.2fMB", float64(memoryUsage)/1024/1024)
	} else {
		memoryUsage = vmStat.Used
		memoryPercent = vmStat.UsedPercent
		logx.Debugf("使用gopsutil获取内存: %.2fMB", float64(memoryUsage)/1024/1024)
	}

	// 获取管理器状态
	status := s.mgr.GetStatus()

	// 计算速率
	duration := now.Sub(s.lastCollect)
	var processingRate float64
	if duration > 0 {
		items := atomic.LoadInt64(&s.totalItems)
		processingRate = float64(items) / duration.Seconds()
	}

	// 计算成功率
	totalProcessed := atomic.LoadInt64(&s.totalProcessed)
	totalSuccess := atomic.LoadInt64(&s.totalSuccess)
	var successRate float64
	if totalProcessed > 0 {
		successRate = float64(totalSuccess) / float64(totalProcessed)
	}

	// 计算缓存命中率
	emailCacheSize := s.mgr.emailCache.Size()
	phoneCacheSize := s.mgr.phoneCache.Size()
	totalSkipped := atomic.LoadInt64(&s.totalSkipped)
	var cacheHitRate float64
	if totalProcessed > 0 {
		cacheHitRate = float64(totalSkipped) / float64(totalProcessed)
	}

	stats := Stats{
		InstanceID:     s.mgr.config.InstanceID,
		RunningTime:    time.Since(s.mgr.startTime).String(),
		SyncMode:       status.Mode,
		CurrentPhase:   status.Phase,
		ProcessingRate: processingRate,
		SuccessRate:    successRate,
		ErrorRate:      1 - successRate,
		CacheHitRate:   cacheHitRate,
		//MemoryUsage:    vmStat.Used,
		//MemoryPercent:  vmStat.UsedPercent,
		MemoryUsage:    memoryUsage,
		MemoryPercent:  memoryPercent,
		GoroutineNum:   runtime.NumGoroutine(),
		TotalProcessed: totalProcessed,
		TotalSuccess:   totalSuccess,
		TotalFailed:    atomic.LoadInt64(&s.totalFailed),
		TotalSkipped:   totalSkipped,
		CurrentQueue:   len(s.mgr.semaphore),
		MaxConcurrent:  s.mgr.config.MaxConcurrent,
		ActiveWorkers:  s.mgr.config.WorkerCount,
		EmailCacheSize: emailCacheSize,
		PhoneCacheSize: phoneCacheSize,
		LastSyncTime:   status.LastSyncAt,
		NextSyncTime:   status.NextSyncAt,
		TotalDuration:  time.Since(s.mgr.startTime).String(),
	}

	// 计算平均批次时间
	batches := atomic.LoadInt64(&s.totalBatches)
	if batches > 0 && s.totalDuration > 0 {
		stats.AvgBatchTime = s.totalDuration.Seconds() / float64(batches)
	}

	// 重置计数器
	s.lastCollect = now
	atomic.StoreInt64(&s.totalItems, 0)

	return stats
}

// RecordBatch 记录批次处理
// 主要职责：原子更新处理统计
// 更新字段：批次数、处理数、成功数、失败数、跳过数
func (s *Statistics) RecordBatch(stats BatchStats, duration time.Duration) {
	// 总批次数
	atomic.AddInt64(&s.totalBatches, 1)
	// 总处理数
	atomic.AddInt64(&s.totalItems, int64(stats.Success+stats.Failed+stats.Skipped))
	// 总成功数
	atomic.AddInt64(&s.totalSuccess, int64(stats.Success))
	// 总失败数
	atomic.AddInt64(&s.totalFailed, int64(stats.Failed))
	// 总跳过数
	atomic.AddInt64(&s.totalSkipped, int64(stats.Skipped))

	s.totalDuration += duration
}

// HealthChecker 健康检查器
type HealthChecker struct {
	mgr       *Manager
	lastCheck time.Time
	failures  int
}

// NewHealthChecker 创建健康检查器
func NewHealthChecker(mgr *Manager) *HealthChecker {
	return &HealthChecker{
		mgr:       mgr,
		lastCheck: time.Now(),
	}
}

// HealthStatus 健康状态
type HealthStatus struct {
	Healthy      bool              `json:"healthy"`
	Message      string            `json:"message"`
	LastCheck    string            `json:"last_check"`
	FailureCount int               `json:"failure_count"`
	Components   []ComponentHealth `json:"components"`
}

// ComponentHealth 组件健康状态
type ComponentHealth struct {
	Name    string `json:"name"`
	Healthy bool   `json:"healthy"`
	Message string `json:"message"`
}

// Check 执行健康检查
func (h *HealthChecker) Check() HealthStatus {
	h.lastCheck = time.Now()

	components := []ComponentHealth{
		h.checkDatabase(),
		h.checkBloomFilter(),
		h.checkMemory(),
		h.checkSyncStatus(),
	}

	// 检查所有组件
	healthy := true
	var messages []string

	for _, comp := range components {
		if !comp.Healthy {
			healthy = false
			messages = append(messages, comp.Message)
		}
	}

	status := HealthStatus{
		Healthy:      healthy,
		LastCheck:    h.lastCheck.Format(time.RFC3339),
		FailureCount: h.failures,
		Components:   components,
	}

	if !healthy {
		h.failures++
		status.Message = fmt.Sprintf("健康检查失败: %s", strings.Join(messages, "; "))
	} else {
		h.failures = 0
		status.Message = "所有组件健康"
	}

	return status
}

// checkDatabase 检查数据库
func (h *HealthChecker) checkDatabase() ComponentHealth {
	comp := ComponentHealth{
		Name: "database",
	}

	if h.mgr.db == nil {
		comp.Healthy = false
		comp.Message = "数据库连接未初始化"
		return comp
	}

	// 执行简单查询
	var count int64
	err := h.mgr.db.Raw("SELECT 1").Count(&count).Error
	if err != nil {
		comp.Healthy = false
		comp.Message = fmt.Sprintf("数据库查询失败: %v", err)
		return comp
	}

	comp.Healthy = true
	comp.Message = "数据库连接正常"
	return comp
}

// checkBloomFilter 检查布隆过滤器
func (h *HealthChecker) checkBloomFilter() ComponentHealth {
	comp := ComponentHealth{
		Name: "bloom_filter",
	}

	if h.mgr.bloomFilter == nil {
		comp.Healthy = false
		comp.Message = "布隆过滤器未初始化"
		return comp
	}

	// 检查布隆过滤器状态
	// 这里假设布隆过滤器提供了健康检查方法
	// 如果没有，可以尝试添加一个测试值

	comp.Healthy = true
	comp.Message = "布隆过滤器正常"
	return comp
}

// checkMemory 检查内存
func (h *HealthChecker) checkMemory() ComponentHealth {
	comp := ComponentHealth{
		Name: "memory",
	}
	// 使用 runtime.MemStats 替代 gopsutil
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	allocMB := float64(memStats.Alloc) / 1024 / 1024
	totalMB := float64(memStats.Sys) / 1024 / 1024
	memoryPercent := (allocMB / totalMB) * 100

	// 检查内存使用率
	memoryLimit := float64(h.mgr.config.MemoryLimitMB)
	if allocMB > memoryLimit {
		comp.Healthy = false
		comp.Message = fmt.Sprintf("内存使用过高: %.2fMB/%.2fMB (%.1f%%)",
			allocMB, memoryLimit, memoryPercent)
		return comp
	}

	comp.Healthy = true
	comp.Message = fmt.Sprintf("内存使用正常: %.2fMB/%.2fMB (%.1f%%)",
		allocMB, memoryLimit, memoryPercent)
	return comp
	//vmStat, err := mem.VirtualMemory()
	//if err != nil {
	//	comp.Healthy = false
	//	comp.Message = fmt.Sprintf("获取内存信息失败: %v", err)
	//	return comp
	//}
	//
	//// 检查内存使用率
	//memoryLimit := float64(h.mgr.config.MemoryLimitMB) * 1024 * 1024
	//if vmStat.Used > uint64(memoryLimit) {
	//	comp.Healthy = false
	//	comp.Message = fmt.Sprintf("内存使用过高: %.2fMB/%.2fMB",
	//		float64(vmStat.Used)/1024/1024,
	//		float64(h.mgr.config.MemoryLimitMB))
	//	return comp
	//}
	//
	//comp.Healthy = true
	//comp.Message = fmt.Sprintf("内存使用正常: %.1f%%", vmStat.UsedPercent)
	//return comp
}

// checkSyncStatus 检查同步状态
func (h *HealthChecker) checkSyncStatus() ComponentHealth {
	comp := ComponentHealth{
		Name: "sync_status",
	}

	status := h.mgr.GetStatus()

	// 检查是否长时间未同步
	if status.LastSyncAt.IsZero() {
		comp.Healthy = true // 首次启动，还未同步
		comp.Message = "等待首次同步"
		return comp
	}

	// 检查最后同步时间
	timeSinceLastSync := time.Since(status.LastSyncAt)
	maxSyncInterval := h.mgr.config.FullSyncInterval * 2

	if timeSinceLastSync > maxSyncInterval {
		comp.Healthy = false
		comp.Message = fmt.Sprintf("同步超时，最后同步时间: %v", status.LastSyncAt)
		return comp
	}

	// 检查错误计数
	if status.ErrorCount > 10 {
		comp.Healthy = false
		comp.Message = fmt.Sprintf("错误计数过高: %d", status.ErrorCount)
		return comp
	}

	comp.Healthy = true
	comp.Message = fmt.Sprintf("同步状态正常，最后同步: %v前", timeSinceLastSync.Truncate(time.Second))
	return comp
}
