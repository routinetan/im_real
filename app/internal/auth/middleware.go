package auth

import (
	"context"
	"net/http"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/google/uuid"
)

type AuthMiddleware struct {
	jwtManager *JWTManager
}

func NewAuthMiddleware(jwtManager *JWTManager) *AuthMiddleware {
	return &AuthMiddleware{
		jwtManager: jwtManager,
	}
}

func (m *AuthMiddleware) AuthRequired(r *ghttp.Request) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    401,
			Message: "认证失败：缺少Token",
			Data:    nil,
		})
		r.Exit()
		return
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    401,
			Message: "认证失败：无效的Token格式",
			Data:    nil,
		})
		r.Exit()
		return
	}

	claims, err := m.jwtManager.ValidateToken(parts[1])
	if err != nil {
		r.Response.WriteJson(ghttp.DefaultHandlerResponse{
			Code:    401,
			Message: "认证失败：Token无效或已过期",
			Data:    nil,
		})
		r.Exit()
		return
	}

	ctx := context.WithValue(r.Context(), "user_id", claims.UserID)
	ctx = context.WithValue(ctx, "username", claims.Username)
	r.SetCtx(ctx)
	r.Middleware.Next()
}

func (m *AuthMiddleware) WebSocketAuthRequired(r *ghttp.Request) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		r.Response.WriteStatus(http.StatusUnauthorized)
		r.Exit()
		return
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		r.Response.WriteStatus(http.StatusUnauthorized)
		r.Exit()
		return
	}

	claims, err := m.jwtManager.ValidateToken(parts[1])
	if err != nil {
		r.Response.WriteStatus(http.StatusUnauthorized)
		r.Exit()
		return
	}

	ctx := context.WithValue(r.Context(), "user_id", claims.UserID)
	ctx = context.WithValue(ctx, "username", claims.Username)
	r.SetCtx(ctx)
	r.Middleware.Next()
}

func GetUserID(ctx context.Context) uuid.UUID {
	if userID, ok := ctx.Value("user_id").(uuid.UUID); ok {
		return userID
	}
	return uuid.Nil
}

func GetUsername(ctx context.Context) string {
	if username, ok := ctx.Value("username").(string); ok {
		return username
	}
	return ""
}
