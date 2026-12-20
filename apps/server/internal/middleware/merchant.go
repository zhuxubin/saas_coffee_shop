package middleware

import (
	"context"
	"net/http"
	"strings"

	"doppio/server/internal/apperr"
	"doppio/server/internal/httpx"
	"doppio/server/internal/security"
)

type MerchantSessionChecker interface {
	EnsureMerchantSession(ctx context.Context, adminUserID, merchantID uint64) error
}

// MerchantAuth 校验商家工作台 JWT（商家独立密钥）并写入登录声明。
func MerchantAuth(tokens *security.TokenManager) func(http.HandlerFunc) http.HandlerFunc {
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
			if claims.Role != security.RoleMerchantOwner || claims.MerchantID == nil {
				httpx.Fail(w, apperr.Forbidden("无权访问商家工作台"))
				return
			}
			ctx := context.WithValue(r.Context(), claimsKey{}, *claims)
			next(w, r.WithContext(ctx))
		}
	}
}

// MerchantSession 在每个商家端请求上校验账号与商家当前状态，停用后已有登录态立即失效。
func MerchantSession(checker MerchantSessionChecker) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			claims, ok := ClaimsFromContext(r.Context())
			if !ok || claims.MerchantID == nil {
				httpx.Fail(w, apperr.Unauthorized("请先登录"))
				return
			}
			if err := checker.EnsureMerchantSession(r.Context(), claims.AdminUserID, *claims.MerchantID); err != nil {
				httpx.Fail(w, err)
				return
			}
			next(w, r)
		}
	}
}
