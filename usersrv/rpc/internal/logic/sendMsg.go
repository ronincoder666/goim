package logic

import (
	"context"
	"github.com/ronincoder666/goim/pkg/conf"
	"github.com/ronincoder666/goim/pkg/utils"
	"github.com/ronincoder666/goim/pkg/xerror"
	"github.com/ronincoder666/goim/usersrv/rpc/internal/svc"
	"github.com/zeromicro/go-zero/core/logx"
)

type SendMsgConfig struct {
	UserID      []int64  //只有填写了这项才会记录
	Accounts    []string // 手机号/邮箱
	AccountType string
	NotifyCode  string          //通知的code
	Type        conf.NotifyType //通知类型
	Params      map[string]any
}

// SendNotifyMsg 发送消息 邮箱验证码或者手机号短信验证码
func SendNotifyMsg(ctx context.Context, svcCtx *svc.ServiceContext, cfg SendMsgConfig) error {
	subject := "华仔 Go IM 验证码"
	switch cfg.Type {
	// 短信验证码
	case conf.NotifyTypeSms:
		// TODO 发送验证码 需要接短信平台
	case conf.NotifyTypeEmail:
		// 获取验证码
		code, ok := cfg.Params["code"].(string)
		if !ok || code == "" {
			return xerror.CaptchaErr.AddMsg("验证码参数错误")
		}
		err := utils.SendEmail(conf.Email{
			From:     cfg.Accounts[0],
			Host:     "smtp.qq.com",
			Secret:   "njazwpidmbjxbfch",
			Nickname: "",
			Port:     465,
			IsSSL:    true,
		}, cfg.Accounts, subject, buildCodeMessage(code))
		if err != nil {
			logx.WithContext(ctx).Error(err)
		}
		return err
	}
	return nil
}

// ✅ buildCodeMessage 初始化验证码消息
func buildCodeMessage(code string) string {
	return "验证码：" + code + "，有效期10分钟"
}
