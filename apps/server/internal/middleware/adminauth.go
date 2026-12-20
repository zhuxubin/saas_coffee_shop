package middleware

import (
	"context"
	"net/http"
	"strings"

	"doppio/server/internal/apperr"
	"doppio/server/internal/httpx"
	"doppio/server/internal/security"
)

type claimsKey struct{}

// ClaimsFromContext 读取 JWT 中间件写入的管理端登录声明。
func ClaimsFromContext(ctx context.Context) (security.AdminClaims, bool) {
	claims, ok := ctx.Value(claimsKey{}).(security.AdminClaims)
	return claims, ok
}

// AdminAuth 校验 Authorization: Bearer <token> 并把声明写入上下文。
func AdminAuth(tokens *security.TokenManager) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			const bearer = "Bearer "
			if !strings.HasPrefix(header, bearer) {
				httpx.Fail(w, apperr.Unauthorized("请先登录"))
				return
			}
			token := strings.TrimSpace(strings.TrimPrefix(header, bearer))
			if token == "" {
				httpx.Fail(w, apperr.Unauthorized("请先登录"))
				return
			}
			claims, err := tokens.ParseAdminToken(token)
			if err != nil {
				httpx.Fail(w, apperr.Unauthorized("登录已失效，请重新登录"))
				return
			}
			ctx := context.WithValue(r.Context(), claimsKey{}, *claims)
			next(w, r.WithContext(ctx))
		}
	}
}

// RequireRole 要求当前登录账号具有指定角色。
func RequireRole(role string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			claims, ok := ClaimsFromContext(r.Context())
			if !ok {
				httpx.Fail(w, apperr.Unauthorized("请先登录"))
				return
			}
			if claims.Role != role {
				httpx.Fail(w, apperr.Forbidden("无权访问该接口"))
				return
			}
			next(w, r)
		}
	}
}
