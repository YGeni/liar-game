// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ExitRoomLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 退出房间
func NewExitRoomLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ExitRoomLogic {
	return &ExitRoomLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ExitRoomLogic) ExitRoom(req *types.ExitRoomReq) (resp *types.ExitRoomResp, err error) {
	// todo: add your logic here and delete this line

	return
}
