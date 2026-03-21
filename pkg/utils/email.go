package utils

import (
	"crypto/tls"
	"fmt"
	"github.com/jordan-wright/email"
	"github.com/ronincoder666/goim/pkg/conf"
	"github.com/ronincoder666/goim/pkg/xerror"

	"net/smtp"
	"strings"
)

// SendEmail 发送邮件
func SendEmail(c conf.Email, to []string, subject string, body string) error {
	if c.Port == 0 {
		c.Port = 465
	}
	// 创建smtp登录
	auth := LoginAuth(c.From, c.Secret)
	e := email.NewEmail()
	if c.Nickname != "" {
		// 昵称
		e.From = fmt.Sprintf("%s <%s>", c.Nickname, c.From)
	} else {
		// 邮箱
		e.From = c.From
	}
	e.To = to
	e.Subject = subject
	e.HTML = []byte(body)
	var err error
	hostAddr := fmt.Sprintf("%s:%d", c.Host, c.Port)
	// 创建smtp客户端
	if c.IsSSL {
		err = e.SendWithTLS(hostAddr, auth, &tls.Config{ServerName: c.Host})
	} else {
		err = e.Send(hostAddr, auth)
	}
	if err != nil && strings.HasPrefix(err.Error(), "short response:") {
		return nil
	}
	return err
}

type loginAuth struct {
	username, password string
}

// LoginAuth is used for smtp login auth
func LoginAuth(username, password string) smtp.Auth {
	return &loginAuth{username, password}
}

func (a *loginAuth) Start(server *smtp.ServerInfo) (string, []byte, error) {
	return "LOGIN", []byte(a.username), nil
}

func (a *loginAuth) Next(fromServer []byte, more bool) ([]byte, error) {
	if more {
		switch string(fromServer) {
		case "Username:":
			return []byte(a.username), nil
		case "Password:":
			return []byte(a.password), nil
		default:
			return nil, xerror.DefaultErr.AddDetail(fromServer)
		}
	}
	return nil, nil
}
