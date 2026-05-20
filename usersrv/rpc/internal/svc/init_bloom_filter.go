package svc

import (
	"github.com/ronincoder666/goim/usersrv/models"
	"github.com/zeromicro/go-zero/core/logx"
)

// InitBloomFilterData 初始化布隆过滤器数据
func (s *ServiceContext) InitBloomFilterData() error {
	if s.BloomFilter == nil {
		logx.Info("布隆过滤器未初始化，跳过数据加载")
		return nil
	}

	// 查询所有已注册的邮箱
	var emails []string
	err := s.GormDB.Model(&models.User{}).
		Where("mail IS NOT NULL AND mail != ''").
		Pluck("mail", &emails).
		Error

	if err != nil {
		logx.Errorf("查询邮箱列表失败: %v", err)
		return err
	}

	logx.Infof("开始初始化邮箱布隆过滤器，邮箱数量: %d", len(emails))

	emailSuccess := 0
	for _, email := range emails {
		if email == "" {
			continue
		}
		if err := s.BloomFilter.AddEmail(email); err != nil {
			logx.Errorf("添加邮箱到布隆过滤器失败, email: %s, error: %v", email, err)
		} else {
			emailSuccess++
		}

		if emailSuccess%1000 == 0 {
			logx.Infof("已添加 %d 个邮箱到布隆过滤器", emailSuccess)
		}
	}

	// 查询所有已注册的手机号
	var phones []string
	err = s.GormDB.Model(&models.User{}).
		Where("phone IS NOT NULL AND phone != ''").
		Pluck("phone", &phones).
		Error

	if err != nil {
		logx.Errorf("查询手机号列表失败: %v", err)
		return err
	}

	logx.Infof("开始初始化手机号布隆过滤器，手机号数量: %d", len(phones))

	phoneSuccess := 0
	for _, phone := range phones {
		if phone == "" {
			continue
		}
		if err := s.BloomFilter.AddPhone(phone); err != nil {
			logx.Errorf("添加手机号到布隆过滤器失败, phone: %s, error: %v", phone, err)
		} else {
			phoneSuccess++
		}

		if phoneSuccess%1000 == 0 {
			logx.Infof("已添加 %d 个手机号到布隆过滤器", phoneSuccess)
		}
	}

	logx.Infof("布隆过滤器初始化完成，成功添加 %d 个邮箱，%d 个手机号",
		emailSuccess, phoneSuccess)
	return nil
}
