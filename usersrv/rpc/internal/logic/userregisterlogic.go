package logic

import (
	"context"
	"github.com/ronincoder666/goim/pkg/conf"
	"github.com/ronincoder666/goim/pkg/utils"
	"github.com/ronincoder666/goim/pkg/xerror"
	"github.com/ronincoder666/goim/usersrv/models"
	"gorm.io/gorm"
	"strings"
	"time"

	"github.com/ronincoder666/goim/usersrv/rpc/internal/svc"
	"github.com/ronincoder666/goim/usersrv/rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserRegisterLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
	uc *utils.UserCtx
}

func NewUserRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserRegisterLogic {
	return &UserRegisterLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
		uc:     utils.GetUserCtx(ctx),
	}
}

// 用户注册
func (l *UserRegisterLogic) UserRegister(in *user.UserRegisterReq) (*user.UserRegisterResp, error) {
	switch in.RegType {
	// 邮箱注册/手机号注册
	case conf.RegEmail, conf.RegPhone:
		return l.handleEmailOrPhone(in)
	default:
		return nil, xerror.NotRealizeErr.AddMsgf(in.RegType)
	}
}

func (l *UserRegisterLogic) handleEmailOrPhone(in *user.UserRegisterReq) (*user.UserRegisterResp, error) {
	// 1、参数校验
	if err := l.validateRegisterReq(in); err != nil {
		return nil, err
	}

	// 2、验证码校验
	account, err := l.verifyCaptcha(in)
	if err != nil {
		return nil, err
	}

	// 3、生成用户信息
	userInfo, err := l.createUserInfo(in, account)
	logx.Infof("注册用户信息组成: %v", userInfo)
	if err != nil {
		return nil, err
	}

	// 4、检查用户是否已存在
	if err := l.checkUserExists(in, userInfo); err != nil {
		return nil, err
	}

	// 填充用户信息并注册
	err = l.HandleRegister(userInfo)
	if err != nil {
		logx.Error("用户注册失败: %v", err)
		return nil, err
	}

	// 5、将用户ID添加到布隆过滤器
	if l.svcCtx.BloomFilter != nil {
		if err := l.svcCtx.BloomFilter.AddInt64(userInfo.Id); err != nil {
			// 布隆过滤器添加失败不影响主流程，记录日志即可
			logx.Errorf("添加用户到布隆过滤器失败, userId: %d, error: %v", userInfo.Id, err)
		} else {
			logx.Infof("用户注册成功并添加到布隆过滤器, userId: %d", userInfo.Id)
		}
	}
	return &user.UserRegisterResp{
		UserId: userInfo.Id,
	}, nil
}

// validateRegisterReq 验证注册请求参数
func (l *UserRegisterLogic) validateRegisterReq(in *user.UserRegisterReq) error {
	// 用户名校验
	if strings.TrimSpace(in.Name) == "" {
		return xerror.ParameterErr.AddMsg("用户名不能为空")
	}

	nameLen := len([]rune(strings.TrimSpace(in.Name)))
	if nameLen < 2 || nameLen > 20 {
		return xerror.ParameterErr.AddMsg("用户名长度需为2-20个字符")
	}

	// 账号格式校验
	if strings.TrimSpace(in.Account) == "" {
		return xerror.ParameterErr.AddMsg("账号不能为空")
	}

	switch in.RegType {
	case conf.RegEmail:
		if !utils.IsEmail(in.Account) {
			return xerror.ParameterErr.AddMsg("邮箱格式不正确")
		}
	case conf.RegPhone:
		if !utils.IsPhone(in.Account) {
			return xerror.ParameterErr.AddMsg("手机号格式不正确")
		}
	default:
		return xerror.ParameterErr.AddMsg("不支持的注册类型")
	}

	// 密码校验
	if strings.TrimSpace(in.Password) == "" {
		return xerror.ParameterErr.AddMsg("密码不能为空")
	}

	// 验证码ID校验
	if strings.TrimSpace(in.CodeID) == "" {
		return xerror.ParameterErr.AddMsg("验证码ID不能为空")
	}

	// 验证码校验
	if strings.TrimSpace(in.Code) == "" {
		return xerror.ParameterErr.AddMsg("验证码不能为空")
	}

	return nil
}

// verifyCaptcha 验证验证码
func (l *UserRegisterLogic) verifyCaptcha(in *user.UserRegisterReq) (string, error) {
	var account string

	switch in.RegType {
	case conf.RegEmail:
		// 邮箱验证码校验
		email := l.svcCtx.Captcha.Verify(l.ctx, conf.CaptchaTypeEmail, conf.CaptchaUseRegister, in.CodeID, in.Code)
		if email == "" || email != in.Account {
			return "", xerror.CaptchaErr.AddMsg("邮箱验证码错误或已过期")
		}
		account = email

	case conf.RegPhone:
		// 手机号验证码校验
		phone := l.svcCtx.Captcha.Verify(l.ctx, conf.CaptchaTypePhone, conf.CaptchaUseRegister, in.CodeID, in.Code)
		if phone == "" || phone != in.Account {
			return "", xerror.CaptchaErr.AddMsg("手机验证码错误或已过期")
		}
		account = phone

	default:
		return "", xerror.ParameterErr.AddMsg("不支持的注册类型")
	}

	return account, nil
}

// createUserInfo 创建用户信息
func (l *UserRegisterLogic) createUserInfo(in *user.UserRegisterReq, verifiedAccount string) (*models.User, error) {
	// 创建用户信息
	userInfo := &models.User{
		// 用户ID
		Id: l.svcCtx.UserID.GetSnowflakeId(),
		// 用户名
		Name: utils.AnyToNullString(strings.TrimSpace(in.Name)),
	}

	// 设置密码
	hashedPwd := utils.MakePwd(in.Password, userInfo.Id, false)
	userInfo.Pwd = utils.AnyToNullString(hashedPwd)
	// 校验密码强度
	if in.Password != "" {
		err := CheckPwd(l.svcCtx, in.Password)
		if err != nil {
			return nil, err
		}
	}

	// 设置账号信息
	switch in.RegType {
	case conf.RegEmail:
		userInfo.Mail = utils.AnyToNullString(verifiedAccount)
	case conf.RegPhone:
		userInfo.Phone = verifiedAccount
	}
	userInfo.Avatar = utils.AnyToNullString(in.Avatar) // 默认头像
	userInfo.Sex = in.Sex                              // 默认性别未知
	userInfo.NowMoney = utils.AnyToNullFloat64(0.00)
	userInfo.Points = 0 // 默认0分
	userInfo.Secret = utils.AnyToNullString("")
	userInfo.Vip = 0 // 默认普通会员
	// 确保last_login_time为NULL
	userInfo.LastLoginTime = time.Date(1000, 1, 1, 0, 0, 0, 0, time.UTC)
	// 设置默认值
	userInfo.CreateTime = time.Now()
	userInfo.UpdateTime = time.Now()

	return userInfo, nil
}

// checkUserExists 先用bloom检查，检查用户是否已存在
func (l *UserRegisterLogic) checkUserExists(in *user.UserRegisterReq, userInfo *models.User) error {
	// 1、先检查布隆过滤器（如果启用）
	if l.svcCtx.BloomFilter != nil {
		switch in.RegType {
		case conf.RegEmail:
			// 先检查布隆过滤器
			exists, err := l.svcCtx.BloomFilter.ExistsEmail(userInfo.Mail.String)
			if err != nil {
				// 布隆过滤器出错，降级到数据库查询
				logx.Errorf("布隆过滤器检查邮箱失败: %v", err)
				return l.checkEmailInDB(userInfo)
			}

			if !exists {
				// 布隆过滤器返回false，说明邮箱一定不存在，直接通过
				logx.Infof("布隆过滤器确认邮箱不存在: %s，跳过数据库查询", userInfo.Mail.String)
				return nil
			} else {
				// 布隆过滤器返回true，说明邮箱可能存在（可能有误判） 需要查询数据库进行确认
				logx.Infof("布隆过滤器认为邮箱可能已存在: %s，进行数据库确认", userInfo.Mail.String)
				return l.checkEmailInDB(userInfo)
			}
		case conf.RegPhone:
			// 先检查布隆过滤器
			exists, err := l.svcCtx.BloomFilter.ExistsPhone(userInfo.Phone)
			logx.Infof("布隆过滤器手机号: %s，是否存在: %s，错误: %v", userInfo.Phone, exists, err)
			if err != nil {
				// 布隆过滤器出错，降级到数据库查询
				logx.Errorf("布隆过滤器检查手机号失败，降级到数据库查询: %v", err)
				return l.checkPhoneInDB(userInfo)
			}

			if !exists {
				// 布隆过滤器返回false，说明手机号一定不存在，直接通过
				logx.Infof("布隆过滤器确认手机号不存在: %s，跳过数据库查询", userInfo.Phone)
				return nil
			} else {
				// 布隆过滤器返回true，说明手机号可能存在（可能有误判）需要查询数据库进行确认
				logx.Infof("布隆过滤器认为手机号可能已存在: %s，进行数据库确认", userInfo.Phone)
				return l.checkPhoneInDB(userInfo)
			}
		}
	} else {
		// 如果没有启用布隆过滤器，直接查询数据库
		switch in.RegType {
		case conf.RegEmail:
			return l.checkEmailInDB(userInfo)
		case conf.RegPhone:
			return l.checkPhoneInDB(userInfo)
		}
	}
	return nil
}

// checkEmailInDB 查询邮箱是否已存在
func (l *UserRegisterLogic) checkEmailInDB(userInfo *models.User) error {
	// 通过邮箱查询用户（需要确保UserModel有这个查询方法）
	exist, err := l.svcCtx.UserModel.FindOne(l.ctx, userInfo.Id)
	if err != nil && !xerror.Is(err, gorm.ErrRecordNotFound) {
		logx.Errorf("查询用户信息失败: %v", err)
		return xerror.DatabaseErr.AddMsg("系统繁忙，请稍后重试")
	}
	if exist != nil && exist.Mail == userInfo.Mail {
		logx.Infof("注册邮箱已存在: %s", exist.Mail)
		return xerror.DuplicateRegisterErr.AddMsg("该邮箱已被注册")
	}
	return nil
}

// checkPhoneInDB 查询手机号是否已存在
func (l *UserRegisterLogic) checkPhoneInDB(userInfo *models.User) error {
	exist, err := l.svcCtx.UserModel.FindOneByPhone(l.ctx, userInfo.Phone)
	if err != nil && !xerror.Is(err, gorm.ErrRecordNotFound) {
		logx.Errorf("查询手机用户失败: %v", err)
		return xerror.DatabaseErr.AddMsg("系统繁忙，请稍后重试")
	}
	if exist != nil {
		logx.Infof("注册手机号已存在: %v", exist)
		return xerror.DuplicateRegisterErr.AddMsg("该手机号已被注册")
	}
	return nil
}

// HandleRegister 注册
func (l *UserRegisterLogic) HandleRegister(in *models.User) error {
	// 注册
	err := l.svcCtx.GormDB.Transaction(func(conn *gorm.DB) error {
		_, err := l.svcCtx.UserModel.Insert(l.ctx, in)
		if err != nil {
			// 判断是否为重复键错误
			if strings.Contains(strings.ToLower(err.Error()), "duplicate") ||
				strings.Contains(strings.ToLower(err.Error()), "unique") {
				return xerror.DuplicateRegisterErr.AddMsg("用户已存在")
			}
			logx.Error("注册插入数据失败: %v", err)
			return err
		}
		return nil
	})

	if err != nil {
		logx.Error("注册事务处理失败: %v", err)
	}
	return err
}
