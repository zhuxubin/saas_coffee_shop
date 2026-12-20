package merchant

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"doppio/server/internal/apperr"
	"doppio/server/internal/httpx"
	"doppio/server/internal/middleware"

	"github.com/zeromicro/go-zero/rest/pathvar"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

type createMerchantResponse struct {
	ID            uint64 `json:"id"`
	StoreID       uint64 `json:"store_id"`
	OwnerUserID   uint64 `json:"owner_user_id"`
	OwnerUsername string `json:"owner_username"`
	Status        string `json:"status"`
}

// Create 创建商家（含负责人账号、门店与默认分类）。
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var in CreateMerchantInput
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Fail(w, err)
		return
	}
	result, err := h.svc.CreateMerchant(r.Context(), in)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.Created(w, createMerchantResponse{
		ID:            result.ID,
		StoreID:       result.StoreID,
		OwnerUserID:   result.OwnerUserID,
		OwnerUsername: result.OwnerUsername,
		Status:        result.Status,
	})
}

type merchantItemDTO struct {
	ID               uint64   `json:"id"`
	Name             string   `json:"name"`
	Status           string   `json:"status"`
	ContactName      string   `json:"contact_name"`
	ContactPhone     string   `json:"contact_phone"`
	StoreID          *uint64  `json:"store_id"`
	StoreName        string   `json:"store_name"`
	StoreAddress     string   `json:"store_address"`
	OnSaleCount      int64    `json:"on_sale_count"`
	OpenTime         string   `json:"open_time"`
	CloseTime        string   `json:"close_time"`
	DeliveryFeeCents int64    `json:"delivery_fee_cents"`
	Rating           *float64 `json:"rating"`
	CreatedAt        string   `json:"created_at"`
}

// List 分页查询商家列表，支持状态筛选与关键字搜索。
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	pagination, err := httpx.ParsePagination(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	q := r.URL.Query()
	items, total, err := h.svc.ListMerchants(r.Context(), ListInput{
		Status:   strings.TrimSpace(q.Get("status")),
		Keyword:  q.Get("keyword"),
		Page:     pagination.Page,
		PageSize: pagination.PageSize,
	})
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	list := make([]merchantItemDTO, 0, len(items))
	for _, item := range items {
		list = append(list, merchantItemDTO{
			ID:               item.ID,
			Name:             item.Name,
			Status:           item.Status,
			ContactName:      item.ContactName,
			ContactPhone:     item.ContactPhone,
			StoreID:          item.StoreID,
			StoreName:        item.StoreName,
			StoreAddress:     item.StoreAddress,
			OnSaleCount:      item.OnSaleCount,
			OpenTime:         item.OpenTime,
			CloseTime:        item.CloseTime,
			DeliveryFeeCents: item.DeliveryFeeCents,
			Rating:           item.Rating,
			CreatedAt:        item.CreatedAt.Format(time.DateTime),
		})
	}
	httpx.OK(w, httpx.PageData{
		List:     list,
		Total:    total,
		Page:     pagination.Page,
		PageSize: pagination.PageSize,
	})
}

type merchantActionRequest struct {
	Action string `json:"action"`
}

type merchantActionResponse struct {
	ID     uint64 `json:"id"`
	Status string `json:"status"`
}

// UpdateStatus 平台管理员执行商家审核、停用与恢复动作。
func (h *Handler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(pathvar.Vars(r)["id"], 10, 64)
	if err != nil || id == 0 {
		httpx.Fail(w, apperr.Invalid("商家 ID 无效"))
		return
	}
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		httpx.Fail(w, apperr.Unauthorized("请先登录"))
		return
	}
	var req merchantActionRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	result, err := h.svc.ChangeStatus(r.Context(), id, strings.TrimSpace(req.Action), claims.AdminUserID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, merchantActionResponse{ID: result.ID, Status: result.Status})
}

type storeSettingsDTO struct {
	MerchantID       uint64 `json:"merchant_id"`
	MerchantName     string `json:"merchant_name"`
	MerchantStatus   string `json:"merchant_status"`
	ContactName      string `json:"contact_name"`
	StoreID          uint64 `json:"store_id"`
	StoreName        string `json:"store_name"`
	Address          string `json:"address"`
	OpenTime         string `json:"open_time"`
	CloseTime        string `json:"close_time"`
	DeliveryFeeCents int64  `json:"delivery_fee_cents"`
}

func toStoreSettingsDTO(settings *StoreSettings) storeSettingsDTO {
	return storeSettingsDTO{
		MerchantID:       settings.MerchantID,
		MerchantName:     settings.MerchantName,
		MerchantStatus:   settings.MerchantStatus,
		ContactName:      settings.ContactName,
		StoreID:          settings.StoreID,
		StoreName:        settings.StoreName,
		Address:          settings.Address,
		OpenTime:         settings.OpenTime,
		CloseTime:        settings.CloseTime,
		DeliveryFeeCents: settings.DeliveryFeeCents,
	}
}

func merchantIDFromContext(r *http.Request) (uint64, error) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok || claims.MerchantID == nil {
		return 0, apperr.Unauthorized("请先登录")
	}
	return *claims.MerchantID, nil
}

// GetStore 返回当前商家负责人的门店设置。
func (h *Handler) GetStore(w http.ResponseWriter, r *http.Request) {
	merchantID, err := merchantIDFromContext(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	settings, err := h.svc.GetStoreSettings(r.Context(), merchantID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, toStoreSettingsDTO(settings))
}

// UpdateStore 修改当前商家负责人的商家与门店设置。
func (h *Handler) UpdateStore(w http.ResponseWriter, r *http.Request) {
	merchantID, err := merchantIDFromContext(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var in UpdateStoreInput
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Fail(w, err)
		return
	}
	settings, err := h.svc.UpdateStoreSettings(r.Context(), merchantID, in)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, toStoreSettingsDTO(settings))
}

type publicStoreDTO struct {
	StoreID          uint64   `json:"store_id"`
	MerchantID       uint64   `json:"merchant_id"`
	MerchantName     string   `json:"merchant_name"`
	StoreName        string   `json:"store_name"`
	Address          string   `json:"address"`
	Rating           *float64 `json:"rating"`
	DeliveryFeeCents int64    `json:"delivery_fee_cents"`
	OpenTime         string   `json:"open_time"`
	CloseTime        string   `json:"close_time"`
	Latitude         *float64 `json:"latitude"`
	Longitude        *float64 `json:"longitude"`
	DistanceMeters   *int64   `json:"distance_meters"`
	CoverImageURL    string   `json:"cover_image_url"`
}

func parseCoordinateQuery(r *http.Request) (*float64, *float64, error) {
	latRaw := strings.TrimSpace(r.URL.Query().Get("lat"))
	lngRaw := strings.TrimSpace(r.URL.Query().Get("lng"))
	if latRaw == "" && lngRaw == "" {
		return nil, nil, nil
	}
	if latRaw == "" || lngRaw == "" {
		return nil, nil, apperr.Invalid("经纬度需同时提供")
	}
	lat, err := strconv.ParseFloat(latRaw, 64)
	if err != nil || lat < -90 || lat > 90 {
		return nil, nil, apperr.Invalid("纬度参数无效")
	}
	lng, err := strconv.ParseFloat(lngRaw, 64)
	if err != nil || lng < -180 || lng > 180 {
		return nil, nil, apperr.Invalid("经度参数无效")
	}
	return &lat, &lng, nil
}

// PublicList 返回顾客端可见的营业门店列表，可选传入经纬度计算距离。
func (h *Handler) PublicList(w http.ResponseWriter, r *http.Request) {
	lat, lng, err := parseCoordinateQuery(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	stores, err := h.svc.ListPublicStores(r.Context(), lat, lng)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	list := make([]publicStoreDTO, 0, len(stores))
	for _, store := range stores {
		list = append(list, publicStoreDTO{
			StoreID:          store.StoreID,
			MerchantID:       store.MerchantID,
			MerchantName:     store.MerchantName,
			StoreName:        store.StoreName,
			Address:          store.Address,
			Rating:           store.Rating,
			DeliveryFeeCents: store.DeliveryFeeCents,
			OpenTime:         store.OpenTime,
			CloseTime:        store.CloseTime,
			Latitude:         store.Latitude,
			Longitude:        store.Longitude,
			DistanceMeters:   store.DistanceMeters,
			CoverImageURL:    store.CoverImageURL,
		})
	}
	httpx.OK(w, map[string]any{"list": list, "total": len(list)})
}
