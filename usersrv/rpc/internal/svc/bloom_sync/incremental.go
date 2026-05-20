package bloom_sync

import (
	"context"
	"fmt"
	"github.com/ronincoder666/goim/usersrv/models"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

// IncrementalSyncer 增量同步器
type IncrementalSyncer struct {
	mgr      *Manager
	lastSync time.Time
}

// NewIncrementalSyncer 创建增量同步器
func NewIncrementalSyncer(mgr *Manager) *IncrementalSyncer {
	return &IncrementalSyncer{
		mgr:      mgr,
		lastSync: time.Now().Add(-time.Hour), // 默认1小时前
	}
}

// Sync 执行增量同步
// 主要职责：同步自上次同步后的新增数据
// 查询条件：基于create_time > lastSync
func (s *IncrementalSyncer) Sync(ctx context.Context) error {
	startTime := time.Now()

	// 1. 查询增量数据（邮箱+手机号）
	newEmails, newPhones, err := s.queryIncrementalData(ctx)
	if err != nil {
		return fmt.Errorf("查询增量数据失败: %w", err)
	}

	// 处理新增邮箱，手机数据
	// 2. 分批次处理新增邮箱
	emailStats := s.processIncrementalEmails(ctx, newEmails)
	// 3. 分批次处理新增手机号
	phoneStats := s.processIncrementalPhones(ctx, newPhones)

	// 4. 更新最后同步时间
	s.lastSync = startTime

	// 记录日志
	if emailStats.Total > 0 || phoneStats.Total > 0 {
		logx.Infof("增量同步完成: 邮箱(%d/%d), 手机号(%d/%d), 耗时: %v",
			emailStats.Success, emailStats.Total,
			phoneStats.Success, phoneStats.Total,
			time.Since(startTime))
	}

	return nil
}

// queryIncrementalData 查询增量数据
func (s *IncrementalSyncer) queryIncrementalData(ctx context.Context) ([]string, []string, error) {
	ctx, cancel := context.WithTimeout(ctx, s.mgr.config.QueryTimeout)
	defer cancel()

	var newEmails []string
	var newPhones []string

	// 使用事务确保一致性
	err := s.mgr.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 查询新增邮箱
		if err := tx.Model(&models.User{}).
			Select("DISTINCT mail").
			Where("mail IS NOT NULL AND mail != '' AND create_time > ?", s.lastSync).
			Pluck("mail", &newEmails).Error; err != nil {
			return fmt.Errorf("查询新增邮箱失败: %w", err)
		}

		// 查询新增手机号
		if err := tx.Model(&models.User{}).
			Select("DISTINCT phone").
			Where("phone IS NOT NULL AND phone != '' AND create_time > ?", s.lastSync).
			Pluck("phone", &newPhones).Error; err != nil {
			return fmt.Errorf("查询新增手机号失败: %w", err)
		}

		return nil
	})

	return newEmails, newPhones, err
}

// processIncrementalEmails 处理增量邮箱
func (s *IncrementalSyncer) processIncrementalEmails(ctx context.Context, emails []string) IncrementalStats {
	var stats IncrementalStats
	stats.Total = len(emails)

	batchSize := s.mgr.config.BatchSize
	for i := 0; i < len(emails); i += batchSize {
		select {
		case <-ctx.Done():
			return stats
		default:
		}

		end := i + batchSize
		if end > len(emails) {
			end = len(emails)
		}

		batch := emails[i:end]
		batchStats := s.addEmailsBatch(batch)
		stats.Success += batchStats.Success
		stats.Failed += batchStats.Failed
	}

	return stats
}

// addEmailsBatch 批量添加邮箱
func (s *IncrementalSyncer) addEmailsBatch(emails []string) BatchStats {
	var stats BatchStats

	for _, email := range emails {
		if email == "" {
			continue
		}

		// 检查缓存
		if _, exists := s.mgr.emailCache.Get(email); exists {
			stats.Skipped++
			continue
		}

		// 添加到布隆过滤器
		if err := s.mgr.bloomFilter.AddEmail(email); err != nil {
			stats.Failed++
			logx.Errorf("增量添加邮箱失败: %v", err)
		} else {
			stats.Success++
			s.mgr.emailCache.Set(email, struct{}{})
		}
	}

	return stats
}

// processIncrementalPhones 处理增量手机号
func (s *IncrementalSyncer) processIncrementalPhones(ctx context.Context, phones []string) IncrementalStats {
	var stats IncrementalStats
	stats.Total = len(phones)

	batchSize := s.mgr.config.BatchSize
	for i := 0; i < len(phones); i += batchSize {
		select {
		case <-ctx.Done():
			return stats
		default:
		}

		end := i + batchSize
		if end > len(phones) {
			end = len(phones)
		}

		batch := phones[i:end]
		batchStats := s.addPhonesBatch(batch)
		stats.Success += batchStats.Success
		stats.Failed += batchStats.Failed
	}

	return stats
}

// addPhonesBatch 批量添加手机号
func (s *IncrementalSyncer) addPhonesBatch(phones []string) BatchStats {
	var stats BatchStats

	for _, phone := range phones {
		if phone == "" {
			continue
		}

		if _, exists := s.mgr.phoneCache.Get(phone); exists {
			stats.Skipped++
			continue
		}

		if err := s.mgr.bloomFilter.AddPhone(phone); err != nil {
			stats.Failed++
			logx.Errorf("增量添加手机号失败: %v", err)
		} else {
			stats.Success++
			s.mgr.phoneCache.Set(phone, struct{}{})
		}
	}

	return stats
}

// IncrementalStats 增量同步统计
type IncrementalStats struct {
	Total   int `json:"total"`   // 总数据量
	Success int `json:"success"` // 成功数
	Failed  int `json:"failed"`  // 失败数
}

// AddRealtimeData 添加实时数据（供外部调用）
// 主要职责：供外部调用的实时添加接口
// 使用场景：用户注册时实时添加到布隆过滤器
// 优化：同时更新缓存避免重复添加
func (s *IncrementalSyncer) AddRealtimeData(email, phone string) error {
	if email != "" {
		// 添加到布隆过滤器
		if err := s.mgr.bloomFilter.AddEmail(email); err != nil {
			return fmt.Errorf("实时添加邮箱失败: %w", err)
		}
		// 添加到缓存
		s.mgr.emailCache.Set(email, struct{}{})
	}

	if phone != "" {
		// 添加到布隆过滤器
		if err := s.mgr.bloomFilter.AddPhone(phone); err != nil {
			return fmt.Errorf("实时添加手机号失败: %w", err)
		}
		// 添加到缓存
		s.mgr.phoneCache.Set(phone, struct{}{})
	}

	return nil
}
