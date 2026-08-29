// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"
	"errors"

	"backend/internal/model"
	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type LoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 登录，获取JWT访问令牌
func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LoginLogic) Login(req *types.LoginReq) (resp *types.LoginResp, err error) {
	if req.Account == "" || req.Password == "" {
		return nil, errors.New("account/password 不能为空")
	}

	// 按账号查询用户
	var user model.User
	if err := l.svcCtx.DB.Where("account = ?", req.Account).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("账号或密码错误")
		}
		return nil, err
	}

	// bcrypt 校验密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, errors.New("账号或密码错误")
	}

	// 签发 token，claims 带 uid/nickname/role，业务侧从 ctx 中取值
	token, err := signJwtToken(l.svcCtx.Config, user.Uid, user.Nickname, user.Role)
	if err != nil {
		return nil, err
	}

	return &types.LoginResp{
		Uid:      user.Uid,
		Nickname: user.Nickname,
		Role:     user.Role,
		Token:    token,
	}, nil
}
