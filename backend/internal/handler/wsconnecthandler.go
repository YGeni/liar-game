// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"backend/internal/logic"
	"backend/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"

	"github.com/golang-jwt/jwt/v4"
)

// WebSocket 长连接入口（GET 升级协议），url 拼接参数：roomId、token；
// 由于浏览器原生 WebSocket 无法自定义 Authorization header，token 改为从 query 取并在本 handler 内校验；
// 校验通过后将 uid/nickname/role 注入 ctx，业务 logic 中通过 ctx.Value 获取；
// 上行 GameOperateReq，下行 GameBroadcastResp
func WsConnectHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tokenStr := r.URL.Query().Get("token")
		if tokenStr == "" {
			http.Error(w, "missing token", http.StatusUnauthorized)
			return
		}

		claims, err := parseJwtToken(svcCtx.Config.Auth.AccessSecret, tokenStr)
		if err != nil {
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}

		// 将身份信息写入 ctx，与 rest.WithJwt 中间件行为保持一致
		ctx := context.WithValue(r.Context(), "uid", fmt.Sprintf("%v", claims["uid"]))
		ctx = context.WithValue(ctx, "nickname", fmt.Sprintf("%v", claims["nickname"]))
		ctx = context.WithValue(ctx, "role", fmt.Sprintf("%v", claims["role"]))

		l := logic.NewWsConnectLogic(ctx, svcCtx)
		err = l.WsConnect()
		if err != nil {
			httpx.ErrorCtx(ctx, w, err)
		} else {
			httpx.Ok(w)
		}
	}
}

// parseJwtToken 校验 JWT 签名与有效期，返回 claims
func parseJwtToken(secret, tokenStr string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil || !token.Valid {
		return nil, errors.New("invalid token")
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid claims")
	}
	return claims, nil
}
