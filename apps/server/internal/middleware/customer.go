package middleware

import (
	"context"
	"net/http"
	"strings"

	"doppio/server/internal/apperr"
	"doppio/server/internal/httpx"
	"doppio/server/internal/security"
)

type customerClaimsKey struct{}

// CustomerClaimsFromContext 读取顾客端 JWT 声明。
func CustomerClaimsFromContext(ctx context.Context) (security.CustomerClaims, bool) {
	claims, ok := ctx.Value(customerClaimsKey{}).(security.CustomerClaims)
	return claims, ok
}

// CustomerAuth 校验顾客端 JWT（顾客独立密钥）并写入上下文。
func CustomerAuth(tokens *security.TokenManager) func(http.HandlerFunc) http.HandlerFunc {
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
			claims, err := tokens.ParseCustomerToken(token)
			if err != nil {
				httpx.Fail(w, apperr.Unauthorized("登录已失效，请重新登录"))
				return
			}
			ctx := context.WithValue(r.Context(), customerClaimsKey{}, *claims)
			next(w, r.WithContext(ctx))
		}
	}
}
