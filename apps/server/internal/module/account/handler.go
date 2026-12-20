package account

import (
	"net/http"
	"strconv"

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

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type adminDTO struct {
	ID         uint64  `json:"id"`
	Username   string  `json:"username"`
	Name       string  `json:"name"`
	Role       string  `json:"role"`
	MerchantID *uint64 `json:"merchant_id"`
	Status     string  `json:"status"`
}

func toAdminDTO(u *AdminUser) adminDTO {
	return adminDTO{
		ID:         u.ID,
		Username:   u.Username,
		Name:       u.Name,
		Role:       u.Role,
		MerchantID: u.MerchantID,
		Status:     u.Status,
	}
}

// Login 平台管理员账号密码登录。
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	user, err := h.svc.AuthenticatePlatformAdmin(r.Context(), req.Username, req.Password)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	token, err := h.svc.IssueToken(user)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, map[string]any{
		"token": token,
		"admin": toAdminDTO(user),
	})
}

// MerchantLogin 商家负责人账号密码登录。
func (h *Handler) MerchantLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	user, err := h.svc.AuthenticateMerchantOwner(r.Context(), req.Username, req.Password)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	token, err := h.svc.IssueMerchantToken(user)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, map[string]any{
		"token": token,
		"admin": toAdminDTO(user),
	})
}

type sendCodeRequest struct {
	Phone string `json:"phone"`
}

// SendCode 发送顾客手机号登录验证码（一期 mock 固定码）。
func (h *Handler) SendCode(w http.ResponseWriter, r *http.Request) {
	var req sendCodeRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	expiresIn, err := h.svc.SendLoginCode(r.Context(), req.Phone)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, map[string]any{"expires_in": expiresIn})
}

type customerLoginRequest struct {
	Phone string `json:"phone"`
	Code  string `json:"code"`
}

type customerDTO struct {
	ID    uint64 `json:"id"`
	Phone string `json:"phone"`
	Name  string `json:"name"`
}

func toCustomerDTO(c *Customer) customerDTO {
	return customerDTO{ID: c.ID, Phone: c.Phone, Name: c.Name}
}

// CustomerLogin 顾客手机号加验证码登录。
func (h *Handler) CustomerLogin(w http.ResponseWriter, r *http.Request) {
	var req customerLoginRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	customer, token, err := h.svc.LoginCustomer(r.Context(), req.Phone, req.Code)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, map[string]any{
		"token":    token,
		"customer": toCustomerDTO(customer),
	})
}

// CustomerProfile 返回当前登录顾客信息。
func (h *Handler) CustomerProfile(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.CustomerClaimsFromContext(r.Context())
	if !ok {
		httpx.Fail(w, apperr.Unauthorized("请先登录"))
		return
	}
	customer, err := h.svc.GetCustomerByID(r.Context(), claims.CustomerID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	if customer.Status != "active" {
		httpx.Fail(w, apperr.Forbidden("账号已停用"))
		return
	}
	httpx.OK(w, toCustomerDTO(customer))
}

func customerContext(r *http.Request) (uint64, error) {
	claims, ok := middleware.CustomerClaimsFromContext(r.Context())
	if !ok {
		return 0, apperr.Unauthorized("请先登录")
	}
	return claims.CustomerID, nil
}

func productIDPathVar(r *http.Request) (uint64, error) {
	id, err := strconv.ParseUint(pathvar.Vars(r)["productId"], 10, 64)
	if err != nil || id == 0 {
		return 0, apperr.Invalid("商品 ID 无效")
	}
	return id, nil
}

type favoriteDTO struct {
	ProductID       uint64 `json:"product_id"`
	MerchantID      uint64 `json:"merchant_id"`
	StoreID         uint64 `json:"store_id"`
	MerchantName    string `json:"merchant_name"`
	StoreName       string `json:"store_name"`
	Name            string `json:"name"`
	FlavorNote      string `json:"flavor_note"`
	BasePriceCents  int64  `json:"base_price_cents"`
	ImageURL        string `json:"image_url"`
	TemperatureType string `json:"temperature_type"`
	Status          string `json:"status"`
}

// ListFavorites 返回当前顾客收藏的商品列表。
func (h *Handler) ListFavorites(w http.ResponseWriter, r *http.Request) {
	customerID, err := customerContext(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	items, err := h.svc.ListFavorites(r.Context(), customerID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	list := make([]favoriteDTO, 0, len(items))
	for _, item := range items {
		list = append(list, favoriteDTO{
			ProductID:       item.ProductID,
			MerchantID:      item.MerchantID,
			StoreID:         item.StoreID,
			MerchantName:    item.MerchantName,
			StoreName:       item.StoreName,
			Name:            item.Name,
			FlavorNote:      item.FlavorNote,
			BasePriceCents:  item.BasePriceCents,
			ImageURL:        item.ImageURL,
			TemperatureType: item.TemperatureType,
			Status:          item.Status,
		})
	}
	httpx.OK(w, map[string]any{"list": list, "total": len(list)})
}

// AddFavorite 收藏指定商品（幂等）。
func (h *Handler) AddFavorite(w http.ResponseWriter, r *http.Request) {
	customerID, err := customerContext(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	productID, err := productIDPathVar(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := h.svc.AddFavorite(r.Context(), customerID, productID); err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, map[string]any{"product_id": productID, "favorited": true})
}

// RemoveFavorite 取消收藏指定商品（幂等）。
func (h *Handler) RemoveFavorite(w http.ResponseWriter, r *http.Request) {
	customerID, err := customerContext(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	productID, err := productIDPathVar(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := h.svc.RemoveFavorite(r.Context(), customerID, productID); err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, map[string]any{"product_id": productID, "favorited": false})
}

// Profile 返回当前登录管理账号信息。
func (h *Handler) Profile(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		httpx.Fail(w, apperr.Unauthorized("请先登录"))
		return
	}
	user, err := h.svc.GetAdminByID(r.Context(), claims.AdminUserID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, toAdminDTO(user))
}
