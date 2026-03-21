package logic

import (
	"context"
	"database/sql"
	"time"

	//"github.com/ronincoder666/goim/user/models"
	models "github.com/ronincoder666/goim/user/models-gorm"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/ronincoder666/goim/user/rpc/internal/svc"
	"github.com/ronincoder666/goim/user/rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateUserLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateUserLogic {
	return &CreateUserLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *CreateUserLogic) CreateUser(in *user.CreateUserReq) (*user.CreateUserResp, error) {
	if in.Phone == "" {
		return nil, status.Error(codes.InvalidArgument, "手机号不能为空")
	}
	if in.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "密码不能为空")
	}

	// 构建模型数据
	userData := &models.UserTest{
		CreateAt: time.Now(),
		UpdateAt: time.Now(),
		Name:     sql.NullString{String: in.Name, Valid: in.Name != ""},
		Phone:    in.Phone,
		Nikename: in.Nikename,
		Password: in.Password,
		Gender:   in.Gender,
		Type:     0,
	}

	// 插入数据
	_, err := l.svcCtx.UserTestModel.Insert(l.ctx, userData)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "创建用户失败: %v", err)
	}

	id := userData.Id

	return &user.CreateUserResp{
		Id: int32(id),
	}, nil
}
