package bloom_sync

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// Checkpoint 检查点管理器
type Checkpoint struct {
	filepath    string
	mu          sync.RWMutex
	data        CheckpointData
	autoSave    bool
	saveCounter int64
}

// CheckpointData 检查点数据
type CheckpointData struct {
	EmailCursor    uint      `json:"email_cursor"`       // 邮箱游标
	PhoneCursor    uint      `json:"phone_cursor"`       // 手机号游标
	LastSyncTime   time.Time `json:"last_sync_time"`     // 最后同步时间
	TotalProcessed int64     `json:"total_processed"`    // 总处理数
	TotalSuccess   int64     `json:"total_success"`      // 总成功数
	TotalFailed    int64     `json:"total_failed"`       // 总失败数
	Version        string    `json:"version"`            // 版本
	Checksum       string    `json:"checksum,omitempty"` // 校验和
}

// NewCheckpoint 创建检查点管理器
func NewCheckpoint(filepath string) *Checkpoint {
	return &Checkpoint{
		filepath: filepath,
		data: CheckpointData{
			Version: "1.0",
		},
		autoSave: true,
	}
}

// Load 加载检查点
// 主要职责：从文件恢复同步进度
// 恢复数据：游标位置、最后同步时间、统计信息
// 容错处理：文件不存在时创建新检查点
func (c *Checkpoint) Load() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// 检查文件是否存在
	if _, err := os.Stat(c.filepath); os.IsNotExist(err) {
		logx.Info("检查点文件不存在，创建新的检查点")
		return nil
	}

	// 读取文件
	data, err := os.ReadFile(c.filepath)
	if err != nil {
		return fmt.Errorf("读取检查点文件失败: %w", err)
	}

	// 解析JSON
	if err := json.Unmarshal(data, &c.data); err != nil {
		return fmt.Errorf("解析检查点数据失败: %w", err)
	}

	logx.Infof("检查点加载成功: 邮箱游标=%d, 手机号游标=%d, 最后同步时间=%v",
		c.data.EmailCursor, c.data.PhoneCursor, c.data.LastSyncTime)

	return nil
}

// Save 保存检查点
func (c *Checkpoint) Save() error {
	c.mu.RLock()
	data := c.data
	c.mu.RUnlock()

	// 序列化数据
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化检查点数据失败: %w", err)
	}

	// 确保目录存在
	dir := filepath.Dir(c.filepath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}

	// 写入文件
	if err := os.WriteFile(c.filepath, jsonData, 0644); err != nil {
		return fmt.Errorf("写入检查点文件失败: %w", err)
	}

	atomic.AddInt64(&c.saveCounter, 1)
	return nil
}

// AutoSave 自动保存检查点
// 主要职责：定时保存进度，防止数据丢失
// 保存策略：处理数据保存
func (c *Checkpoint) AutoSave() {
	if !c.autoSave {
		return
	}

	c.mu.Lock()
	c.data.LastSyncTime = time.Now()
	c.mu.Unlock()
	// 保存处理
	if err := c.Save(); err != nil {
		logx.Errorf("自动保存检查点失败: %v", err)
	}
}

// GetEmailCursor 获取邮箱游标
func (c *Checkpoint) GetEmailCursor() uint {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.data.EmailCursor
}

// SetEmailCursor 设置邮箱游标
func (c *Checkpoint) SetEmailCursor(cursor uint) {
	c.mu.Lock()
	c.data.EmailCursor = cursor
	c.mu.Unlock()

	if c.autoSave && atomic.LoadInt64(&c.saveCounter)%10 == 0 {
		go c.AutoSave()
	}
}

// GetPhoneCursor 获取手机号游标
func (c *Checkpoint) GetPhoneCursor() uint {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.data.PhoneCursor
}

// SetPhoneCursor 设置手机号游标
func (c *Checkpoint) SetPhoneCursor(cursor uint) {
	c.mu.Lock()
	c.data.PhoneCursor = cursor
	c.mu.Unlock()

	if c.autoSave && atomic.LoadInt64(&c.saveCounter)%10 == 0 {
		go c.AutoSave()
	}
}

// ResetEmailCursor 重置邮箱游标
func (c *Checkpoint) ResetEmailCursor() {
	c.SetEmailCursor(0)
}

// ResetPhoneCursor 重置手机号游标
func (c *Checkpoint) ResetPhoneCursor() {
	c.SetPhoneCursor(0)
}

// UpdateStats 更新统计信息
func (c *Checkpoint) UpdateStats(processed, success, failed int64) {
	c.mu.Lock()
	c.data.TotalProcessed += processed
	c.data.TotalSuccess += success
	c.data.TotalFailed += failed
	c.mu.Unlock()
}

// GetStats 获取统计信息
func (c *Checkpoint) GetStats() CheckpointData {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.data
}

// Clear 清除检查点
func (c *Checkpoint) Clear() error {
	c.mu.Lock()
	c.data = CheckpointData{
		Version: "1.0",
	}
	c.mu.Unlock()

	if err := os.Remove(c.filepath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("删除检查点文件失败: %w", err)
	}

	return nil
}

// ProgressTracker 进度跟踪器
type ProgressTracker struct {
	mu        sync.RWMutex
	phase     string
	startTime time.Time
	stats     ProgressStats
}

// ProgressStats 进度统计
type ProgressStats struct {
	Phase      string        `json:"phase"`
	Current    int64         `json:"current"`
	Total      int64         `json:"total"`
	Percentage float64       `json:"percentage"`
	Speed      float64       `json:"speed"` // 条/秒
	Elapsed    time.Duration `json:"elapsed"`
	Remaining  time.Duration `json:"remaining"`
	BatchStats BatchStats    `json:"batch_stats"`
}

// NewProgressTracker 创建进度跟踪器
func NewProgressTracker() *ProgressTracker {
	return &ProgressTracker{
		startTime: time.Now(),
		stats: ProgressStats{
			BatchStats: BatchStats{},
		},
	}
}

// Start 开始跟踪
func (p *ProgressTracker) Start(phase string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.phase = phase
	p.startTime = time.Now()
	p.stats = ProgressStats{
		Phase:      phase,
		BatchStats: BatchStats{},
	}
}

// Update 更新进度
func (p *ProgressTracker) Update(phase string, current, total int64) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.phase = phase
	p.stats.Phase = phase
	p.stats.Current = current
	p.stats.Total = total

	if total > 0 {
		p.stats.Percentage = float64(current) / float64(total) * 100
	}

	// 计算速度
	elapsed := time.Since(p.startTime)
	if elapsed > 0 {
		p.stats.Speed = float64(current) / elapsed.Seconds()
	}

	p.stats.Elapsed = elapsed

	// 计算剩余时间
	if p.stats.Speed > 0 && total > current {
		remaining := float64(total-current) / p.stats.Speed
		p.stats.Remaining = time.Duration(remaining) * time.Second
	}
}

// AddBatchStats 添加批次统计
func (p *ProgressTracker) AddBatchStats(stats BatchStats) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.stats.BatchStats.Success += stats.Success
	p.stats.BatchStats.Failed += stats.Failed
	p.stats.BatchStats.Skipped += stats.Skipped
}

// Complete 完成跟踪
func (p *ProgressTracker) Complete() {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.stats.Phase = "completed"
	p.stats.Percentage = 100
	p.stats.Elapsed = time.Since(p.startTime)
}

// GetStats 获取统计信息
func (p *ProgressTracker) GetStats() ProgressStats {
	p.mu.RLock()
	defer p.mu.RUnlock()

	// 返回副本
	stats := p.stats
	stats.Elapsed = time.Since(p.startTime)

	return stats
}

// GetProgress 获取进度百分比
func (p *ProgressTracker) GetProgress() float64 {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return p.stats.Percentage
}

// IsCompleted 是否完成
func (p *ProgressTracker) IsCompleted() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return p.stats.Percentage >= 100
}
