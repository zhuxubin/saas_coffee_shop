package analytics

import (
	"net/http"
	"strconv"
	"strings"

	"doppio/server/internal/apperr"
	"doppio/server/internal/httpx"
	"doppio/server/internal/middleware"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func parsePeriod(r *http.Request) (int, error) {
	raw := strings.TrimSpace(r.URL.Query().Get("period"))
	if raw == "" {
		return 7, nil
	}
	period, err := strconv.Atoi(raw)
	if err != nil || (period != 7 && period != 30) {
		return 0, apperr.Invalid("period 仅支持 7 或 30")
	}
	return period, nil
}

// MerchantOverview 返回当前商家的经营概览。
func (h *Handler) MerchantOverview(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok || claims.MerchantID == nil {
		httpx.Fail(w, apperr.Unauthorized("请先登录"))
		return
	}
	period, err := parsePeriod(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	overview, err := h.svc.GetMerchantOverview(r.Context(), *claims.MerchantID, period)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, overview)
}

// PlatformOverview 返回平台经营概览。
func (h *Handler) PlatformOverview(w http.ResponseWriter, r *http.Request) {
	period, err := parsePeriod(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	overview, err := h.svc.GetPlatformOverview(r.Context(), period)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, overview)
}
