package bloom_sync

import (
	"context"
	"fmt"
	"github.com/ronincoder666/goim/usersrv/models"
	"runtime"
	"sync"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// FullSyncer 全量同步器
type FullSyncer struct {
	mgr      *Manager
	progress *ProgressTracker
}

// NewFullSyncer 创建全量同步器
func NewFullSyncer(mgr *Manager) *FullSyncer {
	return &FullSyncer{
		mgr:      mgr,
		progress: NewProgressTracker(),
	}
}

// Sync 执行全量同步
// 主要职责：协调整个全量同步流程
func (s *FullSyncer) Sync(ctx context.Context) error {
	startTime := time.Now()
	logx.Info("开始全量同步布隆过滤器数据")

	s.progress.Start("full_sync")

	// 1. 统计用户数据量（总数、有邮箱、有手机号）
	totalStats, err := s.getUserStatistics(ctx)
	if err != nil {
		return fmt.Errorf("获取用户统计数据失败: %w", err)
	}

	logx.Infof("用户统计数据: 总数=%d, 有邮箱=%d, 有手机号=%d",
		totalStats.TotalUsers, totalStats.HasEmail, totalStats.HasPhone)

	// 2. 同步邮箱数据（游标分页+并发处理）
	s.progress.Update("syncing_emails", 0, totalStats.HasEmail)
	emailStart := time.Now()
	if err := s.syncEmailsOptimized(ctx, totalStats.HasEmail); err != nil {
		logx.Errorf("同步邮箱数据失败: %v", err)
		// 继续同步手机号，不中断
	}
	emailDuration := time.Since(emailStart)
	logx.Infof("邮箱同步耗时: %v", emailDuration)

	// 3. 中间清理内存（触发GC）
	runtime.GC()
	time.Sleep(100 * time.Millisecond)

	// 4. 同步手机号数据 （类似邮箱流程）
	s.progress.Update("syncing_phones", 0, totalStats.HasPhone)
	phoneStart := time.Now()
	if err := s.syncPhonesOptimized(ctx, totalStats.HasPhone); err != nil {
		logx.Errorf("同步手机号数据失败: %v", err)
	}
	phoneDuration := time.Since(phoneStart)
	logx.Infof("手机号同步耗时: %v", phoneDuration)

	// 5. 完成同步和统计
	s.progress.Complete()

	duration := time.Since(startTime)
	logx.Infof("全量同步完成，耗时: %v，处理统计: %+v",
		duration, s.progress.GetStats())

	return nil
}

// getUserStatistics 获取用户统计信息
func (s *FullSyncer) getUserStatistics(ctx context.Context) (*UserStats, error) {
	// 直接返回固定值
	return &UserStats{
		TotalUsers: 1000000,
		HasEmail:   1000000,
		HasPhone:   1000000,
	}, nil
	//ctx, cancel := context.WithTimeout(ctx, s.mgr.config.QueryTimeout)
	//defer cancel()
	//
	//var stats UserStats
	//var wg sync.WaitGroup
	//var mu sync.Mutex
	//
	//wg.Add(3)
	//
	//// 总用户数
	//go func() {
	//	defer wg.Done()
	//	var total int64
	//	s.mgr.db.WithContext(ctx).Model(&models.User{}).Count(&total)
	//	mu.Lock()
	//	stats.TotalUsers = total
	//	mu.Unlock()
	//}()
	//
	//// 有邮箱的用户数
	//go func() {
	//	defer wg.Done()
	//	var emailCount int64
	//	s.mgr.db.WithContext(ctx).Model(&models.User{}).
	//		Where("mail IS NOT NULL AND mail != ''").
	//		Count(&emailCount)
	//	mu.Lock()
	//	stats.HasEmail = emailCount
	//	mu.Unlock()
	//}()
	//
	//// 有手机号的用户数
	//go func() {
	//	defer wg.Done()
	//	var phoneCount int64
	//	s.mgr.db.WithContext(ctx).Model(&models.User{}).
	//		Where("phone IS NOT NULL AND phone != ''").
	//		Count(&phoneCount)
	//	mu.Lock()
	//	stats.HasPhone = phoneCount
	//	mu.Unlock()
	//}()
	//
	//wg.Wait()
	//return &stats, nil
}

// syncEmailsOptimized 优化后的邮箱同步
// 主要职责：高效同步百万级邮箱数据

func (s *FullSyncer) syncEmailsOptimized(ctx context.Context, total int64) error {
	// 1. 游标分页避免深分页问题
	cursor := s.mgr.checkpoint.GetEmailCursor()
	if cursor == 0 {
		logx.Info("开始同步邮箱数据")
	} else {
		logx.Infof("从断点继续同步邮箱数据，游标: %d", cursor)
	}

	// 2. 增加每页查询数量，提高吞吐量
	pageSize := 5000 // 增加到5000条每页
	if pageSize > s.mgr.config.QueryPageSize {
		pageSize = s.mgr.config.QueryPageSize
	}

	var lastID uint = cursor
	processed := int64(0)
	page := 0
	startTime := time.Now()

	// 3. 并发处理（5个并发goroutine）
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		// 查询一页数据
		users, err := s.queryEmailPage(ctx, lastID, pageSize)
		if err != nil {
			return fmt.Errorf("查询邮箱数据失败: %w", err)
		}

		if len(users) == 0 {
			break
		}

		// 并发处理，提高速度
		_ = s.processEmailBatchConcurrent(ctx, users)

		// 更新游标和进度
		lastID = users[len(users)-1].ID
		processed += int64(len(users))
		page++

		// 4. 定期保存检查点（每5页）（降低频率）
		if page%5 == 0 { // 从20%改为5%
			s.mgr.checkpoint.SetEmailCursor(lastID)
			if s.mgr.config.EnableCheckpoint {
				s.mgr.checkpoint.Save()
			}
		}

		// 更新进度
		s.progress.Update("syncing_emails", processed, total)

		// 5. 进度显示和速度计算
		if page%20 == 0 { // 每20页显示一次
			elapsed := time.Since(startTime)
			rate := float64(processed) / elapsed.Seconds()
			logx.Infof("邮箱同步进度: %d/%d (%.2f%%)，速度: %.2f条/秒",
				processed, total, float64(processed)/float64(total)*100, rate)

			// 6. 定期清理内存
			runtime.GC()
		}

		// 批次控制
		if len(users) < pageSize {
			break
		}

		// 减少限速时间，提高速度
		time.Sleep(20 * time.Millisecond) // 从50ms减少到20ms
	}

	// 7. 重置检查点
	s.mgr.checkpoint.ResetEmailCursor()

	elapsed := time.Since(startTime)
	rate := float64(processed) / elapsed.Seconds()
	logx.Infof("邮箱数据同步完成，共处理 %d 条记录，耗时: %v，平均速度: %.2f条/秒",
		processed, elapsed, rate)
	return nil
}

// processEmailBatchConcurrent 并发处理邮箱批次
// 主要职责：将一批数据分片并发处理
func (s *FullSyncer) processEmailBatchConcurrent(ctx context.Context, records []EmailRecord) BatchStats {
	if len(records) == 0 {
		return BatchStats{}
	}

	// 增加并发数，提高处理速度
	// 1. 根据并发数计算分片大小
	concurrent := 5 // 使用5个并发
	chunkSize := len(records) / concurrent
	if chunkSize < 1 {
		chunkSize = 1
	}

	var wg sync.WaitGroup
	statsChan := make(chan BatchStats, concurrent)

	// 分发任务
	// 2. 每个分片独立goroutine处理
	for i := 0; i < len(records); i += chunkSize {
		end := i + chunkSize
		if end > len(records) {
			end = len(records)
		}

		chunk := records[i:end]
		wg.Add(1)

		go func(chunk []EmailRecord) {
			defer wg.Done()
			stats := s.processEmailChunkDirect(chunk)
			// 3. 使用channel收集结果
			statsChan <- stats
		}(chunk)
	}

	// 4. 等待所有任务完成
	go func() {
		wg.Wait()
		close(statsChan)
	}()

	// 5. 汇总统计
	var totalStats BatchStats
	for stats := range statsChan {
		totalStats.Success += stats.Success
		totalStats.Failed += stats.Failed
		totalStats.Skipped += stats.Skipped
	}

	return totalStats
}

// processEmailChunkDirect 直接处理邮箱分片
func (s *FullSyncer) processEmailChunkDirect(records []EmailRecord) BatchStats {
	var stats BatchStats
	var batch []string
	batchSize := 50 // 减小批处理大小，减少Redis压力

	for _, record := range records {
		if record.Email == "" {
			stats.Skipped++
			continue
		}

		// 检查缓存
		if _, exists := s.mgr.emailCache.Get(record.Email); exists {
			stats.Skipped++
			continue
		}

		batch = append(batch, record.Email)

		// 达到批量大小时处理
		if len(batch) >= batchSize {
			batchStats := s.addEmailsToBloomFilter(batch)
			stats.Success += batchStats.Success
			stats.Failed += batchStats.Failed
			batch = nil
		}
	}

	// 处理剩余数据
	if len(batch) > 0 {
		batchStats := s.addEmailsToBloomFilter(batch)
		stats.Success += batchStats.Success
		stats.Failed += batchStats.Failed
	}

	return stats
}

// syncPhonesOptimized 优化后的手机号同步
func (s *FullSyncer) syncPhonesOptimized(ctx context.Context, total int64) error {
	cursor := s.mgr.checkpoint.GetPhoneCursor()
	if cursor == 0 {
		logx.Info("开始同步手机号数据")
	} else {
		logx.Infof("从断点继续同步手机号数据，游标: %d", cursor)
	}

	// 增加每页查询数量
	pageSize := 5000
	if pageSize > s.mgr.config.QueryPageSize {
		pageSize = s.mgr.config.QueryPageSize
	}

	var lastID uint = cursor
	processed := int64(0)
	page := 0
	startTime := time.Now()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		// 查询一页数据
		var records []PhoneRecord
		err := s.mgr.db.WithContext(ctx).Model(&models.User{}).
			Select("id, phone").
			Where("id > ?", lastID).
			Order("id ASC").
			Limit(pageSize).
			Find(&records).Error

		if err != nil {
			return fmt.Errorf("查询手机号数据失败: %w", err)
		}

		if len(records) == 0 {
			break
		}

		// 并发处理
		_ = s.processPhoneBatchConcurrent(ctx, records)

		lastID = records[len(records)-1].ID
		processed += int64(len(records))
		page++

		// 更新进度
		s.progress.Update("syncing_phones", processed, total)

		if page%20 == 0 {
			elapsed := time.Since(startTime)
			rate := float64(processed) / elapsed.Seconds()
			logx.Infof("手机号同步进度: %d/%d (%.2f%%)，速度: %.2f条/秒",
				processed, total, float64(processed)/float64(total)*100, rate)
			runtime.GC()
		}

		if len(records) < pageSize {
			break
		}

		time.Sleep(20 * time.Millisecond)
	}

	s.mgr.checkpoint.ResetPhoneCursor()

	elapsed := time.Since(startTime)
	rate := float64(processed) / elapsed.Seconds()
	logx.Infof("手机号数据同步完成，共处理 %d 条记录，耗时: %v，平均速度: %.2f条/秒",
		processed, elapsed, rate)
	return nil
}

// processPhoneBatchConcurrent 并发处理手机号批次
func (s *FullSyncer) processPhoneBatchConcurrent(ctx context.Context, records []PhoneRecord) BatchStats {
	if len(records) == 0 {
		return BatchStats{}
	}

	concurrent := 5
	chunkSize := len(records) / concurrent
	if chunkSize < 1 {
		chunkSize = 1
	}

	var wg sync.WaitGroup
	statsChan := make(chan BatchStats, concurrent)

	// 分发任务
	for i := 0; i < len(records); i += chunkSize {
		end := i + chunkSize
		if end > len(records) {
			end = len(records)
		}

		chunk := records[i:end]
		wg.Add(1)

		go func(chunk []PhoneRecord) {
			defer wg.Done()
			stats := s.processPhoneChunkDirect(chunk)
			statsChan <- stats
		}(chunk)
	}

	// 等待所有任务完成
	go func() {
		wg.Wait()
		close(statsChan)
	}()

	// 汇总统计
	var totalStats BatchStats
	for stats := range statsChan {
		totalStats.Success += stats.Success
		totalStats.Failed += stats.Failed
		totalStats.Skipped += stats.Skipped
	}

	return totalStats
}

// processPhoneChunkDirect 直接处理手机号分片
func (s *FullSyncer) processPhoneChunkDirect(records []PhoneRecord) BatchStats {
	var stats BatchStats
	var batch []string
	batchSize := 50

	for _, record := range records {
		if record.Phone == "" {
			stats.Skipped++
			continue
		}

		// 检查缓存
		if _, exists := s.mgr.phoneCache.Get(record.Phone); exists {
			stats.Skipped++
			continue
		}

		batch = append(batch, record.Phone)

		// 达到批量大小时处理
		if len(batch) >= batchSize {
			batchStats := s.addPhonesToBloomFilter(context.Background(), batch)
			stats.Success += batchStats.Success
			stats.Failed += batchStats.Failed
			batch = nil
		}
	}

	// 处理剩余数据
	if len(batch) > 0 {
		batchStats := s.addPhonesToBloomFilter(context.Background(), batch)
		stats.Success += batchStats.Success
		stats.Failed += batchStats.Failed
	}

	return stats
}

// queryEmailPage 查询邮箱分页数据
func (s *FullSyncer) queryEmailPage(ctx context.Context, lastID uint, limit int) ([]EmailRecord, error) {
	ctx, cancel := context.WithTimeout(ctx, s.mgr.config.QueryTimeout)
	defer cancel()

	var records []EmailRecord
	err := s.mgr.db.WithContext(ctx).Model(&models.User{}).
		Select("id, mail as email").
		// AND mail IS NOT NULL AND mail != ''
		Where("id > ?", lastID).
		Order("id ASC").
		Limit(limit).
		Find(&records).Error

	return records, err
}

// addEmailsToBloomFilter 添加邮箱到布隆过滤器
func (s *FullSyncer) addEmailsToBloomFilter(emails []string) BatchStats {
	var stats BatchStats

	for _, email := range emails {
		// 限流
		s.mgr.limiter.Take()

		// 获取信号量
		s.mgr.semaphore <- struct{}{}

		// 添加到布隆过滤器
		err := s.mgr.bloomFilter.AddEmail(email)

		// 释放信号量
		<-s.mgr.semaphore

		if err != nil {
			stats.Failed++
			logx.Errorf("添加邮箱到布隆过滤器失败: %v", err)
		} else {
			stats.Success++
			// 更新缓存
			s.mgr.emailCache.Set(email, struct{}{})
		}
	}

	return stats
}

// addPhonesToBloomFilter 添加手机号到布隆过滤器
func (s *FullSyncer) addPhonesToBloomFilter(ctx context.Context, phones []string) BatchStats {
	var stats BatchStats

	for _, phone := range phones {
		// 限流
		s.mgr.limiter.Take()

		// 获取信号量
		select {
		case s.mgr.semaphore <- struct{}{}:
			// 成功获取信号量
		case <-ctx.Done():
			// 上下文被取消
			return stats
		}

		// 添加到布隆过滤器
		err := s.mgr.bloomFilter.AddPhone(phone)

		// 释放信号量
		<-s.mgr.semaphore

		if err != nil {
			stats.Failed++
			logx.Errorf("添加手机号到布隆过滤器失败: %v", err)
		} else {
			stats.Success++
			// 更新缓存
			s.mgr.phoneCache.Set(phone, struct{}{})
		}
	}

	return stats
}

// EmailRecord 数据类型定义
type EmailRecord struct {
	ID    uint   `gorm:"column:id"`
	Email string `gorm:"column:email"`
}

// PhoneRecord 手机号记录数据类型定义
type PhoneRecord struct {
	ID    uint   `gorm:"column:id"`
	Phone string `gorm:"column:phone"`
}

// UserStats 用户统计数据
type UserStats struct {
	TotalUsers int64 `json:"total_users"` // 总用户数
	HasEmail   int64 `json:"has_email"`   // 有邮箱的用户数
	HasPhone   int64 `json:"has_phone"`   // 有手机号的用户数
}

// BatchStats 批次统计数据
type BatchStats struct {
	Success int `json:"success"` // 成功
	Failed  int `json:"failed"`  // 失败
	Skipped int `json:"skipped"` // 跳过（缓存命中）
}
