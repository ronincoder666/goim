package logic

import (
	"context"
	"github.com/ronincoder666/goim/pkg/conf"
	"github.com/ronincoder666/goim/pkg/utils"
	"github.com/ronincoder666/goim/pkg/xerror"

	"github.com/ronincoder666/goim/usersrv/rpc/internal/svc"
	"github.com/ronincoder666/goim/usersrv/rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserCaptchaLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUserCaptchaLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserCaptchaLogic {
	return &UserCaptchaLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 生成验证码
func (l *UserCaptchaLogic) UserCaptcha(in *user.UserCaptchaReq) (*user.UserCaptchaResp, error) {
	var (
		codeID string
		code   string
	)

	// 只有当 in.Code 为空时才生成新的验证码
	if in.Code == "" {
		// 随机生成验证码 id
		codeID = utils.Random(20, 1)
		code = utils.Random(l.svcCtx.CaptchaLen, 0)
		l.Infof("生成验证码 code:%v, codeID:%v, account:%v, len:%d", code, codeID, in.Account, l.svcCtx.CaptchaLen)
	} else {
		// 如果提供了验证码，使用现有的 codeID 和 code
		codeID = in.CodeID
		code = in.Code
		l.Infof("使用提供的验证码 code:%v, codeID:%v, account:%v, len:%d", code, codeID, in.Account, l.svcCtx.CaptchaLen)
	}

	// 判断验证码类型是手机号验证码或者邮箱验证码 且 账号为空（这里指手机号或者邮箱）
	if utils.SliceIn(in.Type, conf.CaptchaTypePhone, conf.CaptchaTypeEmail) && in.Account == "" {
		return nil, xerror.ParameterErr.AddMsg("account 不能为空")
	}

	// 获取用户 IP
	ip := l.safeGetIP()
	switch in.Type {
	// 图形验证码 或者 手机验证码
	case conf.CaptchaTypeImage:
	case conf.CaptchaTypePhone, conf.CaptchaTypeEmail:
		if err := l.handlePhoneOrEmailCaptcha(in, code, ip); err != nil {
			return nil, err
		}
	default:
		return nil, xerror.ParameterErr.AddMsgf("不支持的验证码方式: %v", in.Type)
	}
	// 存储验证码
	err := l.svcCtx.Captcha.Store(l.ctx, in.Type, in.Use, codeID, code, in.Account, conf.CaptchaExpire)
	if err != nil {
		return nil, err
	}
	l.Infof("获取验证码 code:%v codeID:%v", code, codeID)
	// 返回验证码
	return &user.UserCaptchaResp{Code: code, CodeID: codeID, Expire: conf.CaptchaExpire}, nil

}

// handlePhoneOrEmailCaptcha 处理手机号或邮箱验证码逻辑
func (l *UserCaptchaLogic) handlePhoneOrEmailCaptcha(in *user.UserCaptchaReq, code, ip string) error {
	// 获取对应的限制器和配置
	accountLimiter, ipLimiter, accountType, notifyType := l.getCaptchaConfig(in.Type)
	if accountLimiter == nil || ipLimiter == nil {
		l.Errorf("不支持的验证码类型: %v", in.Type)
		return xerror.ParameterErr.AddMsgf("不支持的验证码类型: %v", in.Type)
	}

	// 验证图形验证码（如果需要）
	imgAuth, err := l.verifyImageCaptchaIfNeeded(in)
	if err != nil {
		l.Errorf("校验验证码失败: %v", err)
		return err
	}

	// 检查注册/忘记密码场景下的图形验证码要求
	if err := l.checkImageCaptchaRequirement(in, imgAuth); err != nil {
		l.Errorf("图形验证码验证失败: %v", err)
		return err
	}

	// 检查账号和IP限制
	if err := l.checkLimits(in.Account, ip, accountLimiter, ipLimiter); err != nil {
		return err
	}

	// 发送验证码
	if err := l.sendCaptcha(in, code, accountType, notifyType); err != nil {
		return err
	}

	// 应用限制
	l.applyLimits(in.Account, ip, accountLimiter, ipLimiter)

	return nil
}

// getCaptchaConfig 根据验证码类型获取对应的配置
func (l *UserCaptchaLogic) getCaptchaConfig(captchaType string) (accountLimiter *utils.Limit, ipLimiter *utils.Limit, accountType, notifyType string) {
	switch captchaType {
	case conf.CaptchaTypePhone:
		return l.svcCtx.CaptchaLimit.PhoneAccount, l.svcCtx.CaptchaLimit.PhoneIp,
			conf.AccountTypePhone, conf.NotifyTypeSms
	case conf.CaptchaTypeEmail:
		return l.svcCtx.CaptchaLimit.EmailAccount, l.svcCtx.CaptchaLimit.EmailIp,
			conf.AccountTypeEmail, conf.NotifyTypeEmail
	default:
		return nil, nil, "", ""
	}
}

// verifyImageCaptchaIfNeeded 验证图形验证码（如果需要）
func (l *UserCaptchaLogic) verifyImageCaptchaIfNeeded(in *user.UserCaptchaReq) (bool, error) {
	if in.Code == "" {
		return false, nil
	}

	// 验证验证码有效性
	account := l.svcCtx.Captcha.Verify(l.ctx, conf.CaptchaTypeImage, in.Use, in.CodeID, in.Code)
	if account == "" {
		l.Errorf("图形验证码验证失败, codeID:%v, code:%v", in.CodeID, in.Code)
		return false, xerror.CaptchaErr
	}

	return true, nil
}

// checkImageCaptchaRequirement 检查图形验证码要求
func (l *UserCaptchaLogic) checkImageCaptchaRequirement(in *user.UserCaptchaReq, imgAuth bool) error {
	// 对于注册和忘记密码场景，需要图形验证码
	if utils.SliceIn(in.Use, conf.CaptchaUseRegister, conf.CaptchaUseForgetPwd) {
		if in.Code != "" && !imgAuth {
			return xerror.CaptchaErr.AddMsg("请先填写图形验证码")
		}
	}
	return nil
}

// checkLimits 检查账号和IP限制
func (l *UserCaptchaLogic) checkLimits(account, ip string, accountLimiter *utils.Limit, ipLimiter *utils.Limit) error {
	// 检测账号是否受限制
	if accountLimiter.CheckLimit(l.ctx, account) {
		return xerror.AccountOrIpForbidden.WithMsg("获取验证码太频繁,请稍后再试")
	}

	// 检测IP是否受限制
	if ip != "" && ipLimiter.CheckLimit(l.ctx, ip) {
		return xerror.AccountOrIpForbidden.WithMsg("获取验证码太频繁,请稍后再试")
	}

	return nil
}

// sendCaptcha 发送验证码
func (l *UserCaptchaLogic) sendCaptcha(in *user.UserCaptchaReq, code, accountType, notifyType string) error {
	l.Infof("发送验证码 code:%s, account:%s", code, in.Account)

	// 根据使用场景选择通知代码
	notifyCode := l.getNotifyCodeByUse(in.Use)

	err := SendNotifyMsg(l.ctx, l.svcCtx, SendMsgConfig{
		Accounts:    []string{in.Account},
		AccountType: accountType,
		NotifyCode:  notifyCode,
		Type:        notifyType,
		Params:      map[string]any{"code": code, "expr": conf.CaptchaExpire / 60},
	})

	if err != nil {
		l.Errorf("发送验证码失败: %v", err)
		return err
	}

	return nil
}

// getNotifyCodeByUse 根据使用场景获取通知代码
func (l *UserCaptchaLogic) getNotifyCodeByUse(use string) string {
	switch use {
	case conf.CaptchaUseRegister:
		return conf.NotifyCodeUserRegisterCaptcha
	case conf.CaptchaUseForgetPwd:
		return conf.NotifyCodeUserChangePwdCaptcha
	default:
		return conf.NotifyCodeUserRegisterCaptcha
	}
}

// applyLimits 应用限制
func (l *UserCaptchaLogic) applyLimits(account, ip string, accountLimiter *utils.Limit, ipLimiter *utils.Limit) {
	accountLimiter.LimitIt(l.ctx, account)
	if ip != "" {
		ipLimiter.LimitIt(l.ctx, ip)
	}
}

// 安全获取 IP
func (l *UserCaptchaLogic) safeGetIP() string {
	if l.ctx == nil {
		l.Error("上下文为空，无法获取 IP")
		return "127.0.0.1"
	}

	userCtx := utils.GetUserCtxNoNil(l.ctx)
	if userCtx == nil {
		l.Error("从上下文中获取 UserContext 失败")
		return "127.0.0.1"
	}
	l.Info("从上下文中获取 UserContext 成功", "IP:%s", userCtx.IP)
	return userCtx.IP
}
