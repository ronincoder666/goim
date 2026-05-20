package logic

import (
	"github.com/ronincoder666/goim/pkg/utils"
	"github.com/ronincoder666/goim/pkg/xerror"
	"github.com/ronincoder666/goim/usersrv/rpc/internal/svc"
)

// CheckPwd 检测密码是否符合规范
func CheckPwd(svcCtx *svc.ServiceContext, pwd string) error {
	if svcCtx.Config.UserOpt.NeedPassWord &&
		utils.CheckPasswordLevel(pwd) < svcCtx.Config.UserOpt.PassLevel {
		return xerror.PasswordLevel
	}
	return nil
}
