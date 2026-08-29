// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"
	"errors"

	"backend/internal/model"
	"backend/internal/svc"
	"backend/internal/types"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
	"golang.org/x/crypto/bcrypt"
)

type RegisterLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 注册，默认角色为 player(普通玩家)
func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RegisterLogic) Register(req *types.RegisterReq) (resp *types.RegisterResp, err error) {
	if req.Account == "" || req.Password == "" || req.Nickname == "" {
		return nil, errors.New("account/password/nickname 不能为空")
	}

	// 账号唯一性校验
	var count int64
	if err := l.svcCtx.DB.Model(&model.User{}).
		Where("account = ?", req.Account).
		Count(&count).Error; err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, errors.New("账号已存在")
	}

	// 密码 bcrypt 哈希，不存明文
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Uid:      uuid.NewString(),
		Account:  req.Account,
		Password: string(hash),
		Nickname: req.Nickname,
		// 注册默认角色为普通玩家
		Role: model.RolePlayer,
	}
	if err := l.svcCtx.DB.Create(user).Error; err != nil {
		return nil, err
	}

	// 注册成功直接签发 token
	token, err := signJwtToken(l.svcCtx.Config, user.Uid, user.Nickname, user.Role)
	if err != nil {
		return nil, err
	}

	return &types.RegisterResp{
		Uid:      user.Uid,
		Nickname: user.Nickname,
		Role:     user.Role,
		Token:    token,
	}, nil
}
