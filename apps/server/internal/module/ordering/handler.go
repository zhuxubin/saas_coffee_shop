package ordering

import (
	"fmt"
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

func pathID(r *http.Request) (uint64, error) {
	id, err := strconv.ParseUint(pathvar.Vars(r)["id"], 10, 64)
	if err != nil || id == 0 {
		return 0, apperr.Invalid("ID 无效")
	}
	return id, nil
}

func customerIDFromRequest(r *http.Request) (uint64, error) {
	claims, ok := middleware.CustomerClaimsFromContext(r.Context())
	if !ok {
		return 0, apperr.Unauthorized("请先登录")
	}
	return claims.CustomerID, nil
}

type slotDTO struct {
	StartAt string `json:"start_at"`
	EndAt   string `json:"end_at"`
	Label   string `json:"label"`
}

type slotsDTO struct {
	Date                string    `json:"date"`
	BusinessDate        string    `json:"business_date"`
	Mode                string    `json:"mode"`
	IsOpenNow           bool      `json:"is_open_now"`
	AsapAvailable       bool      `json:"asap_available"`
	AsapExpectedStartAt string    `json:"asap_expected_start_at"`
	Slots               []slotDTO `json:"slots"`
}

// Slots 返回门店在指定日期与履约方式下的可选时点或时段。
func (h *Handler) Slots(w http.ResponseWriter, r *http.Request) {
	storeID, err := pathID(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	q := r.URL.Query()
	result, err := h.svc.ListSlots(r.Context(), storeID, q.Get("date"), q.Get("mode"))
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	slots := make([]slotDTO, 0, len(result.Slots))
	for _, slot := range result.Slots {
		label := slot.StartAt.Format("15:04")
		if result.Mode == ModeDelivery {
			label = fmt.Sprintf("%s–%s", slot.StartAt.Format("15:04"), slot.EndAt.Format("15:04"))
		}
		slots = append(slots, slotDTO{
			StartAt: slot.StartAt.Format(clockLayout),
			EndAt:   slot.EndAt.Format(clockLayout),
			Label:   label,
		})
	}
	asapAt := ""
	if !result.AsapExpectedAt.IsZero() {
		asapAt = result.AsapExpectedAt.Format(clockLayout)
	}
	httpx.OK(w, slotsDTO{
		Date:                result.Date,
		BusinessDate:        result.BusinessDate,
		Mode:                result.Mode,
		IsOpenNow:           result.IsOpenNow,
		AsapAvailable:       result.AsapAvailable,
		AsapExpectedStartAt: asapAt,
		Slots:               slots,
	})
}

type orderItemDTO struct {
	ProductID       uint64 `json:"product_id"`
	ProductName     string `json:"product_name"`
	ImageURL        string `json:"image_url"`
	SpecText        string `json:"spec_text"`
	UnitPriceCents  int64  `json:"unit_price_cents"`
	Qty             int    `json:"qty"`
	LineAmountCents int64  `json:"line_amount_cents"`
}

type orderDTO struct {
	ID               uint64         `json:"id"`
	OrderNo          string         `json:"order_no"`
	Status           string         `json:"status"`
	FulfillmentMode  string         `json:"fulfillment_mode"`
	TimeMode         string         `json:"time_mode"`
	ExpectedStartAt  string         `json:"expected_start_at"`
	ExpectedEndAt    string         `json:"expected_end_at"`
	PickupCode       string         `json:"pickup_code"`
	BusinessDate     string         `json:"business_date"`
	MerchantID       uint64         `json:"merchant_id"`
	MerchantName     string         `json:"merchant_name"`
	StoreID          uint64         `json:"store_id"`
	StoreName        string         `json:"store_name"`
	StoreAddress     string         `json:"store_address"`
	CustomerName     string         `json:"customer_name"`
	CustomerPhone    string         `json:"customer_phone"`
	ContactName      string         `json:"contact_name"`
	ContactPhone     string         `json:"contact_phone"`
	AddressDetail    string         `json:"address_detail"`
	Note             string         `json:"note"`
	ItemsAmountCents int64          `json:"items_amount_cents"`
	DeliveryFeeCents int64          `json:"delivery_fee_cents"`
	TotalAmountCents int64          `json:"total_amount_cents"`
	CreatedAt        string         `json:"created_at"`
	Items            []orderItemDTO `json:"items"`
}

func toOrderDTO(order *Order) orderDTO {
	items := make([]orderItemDTO, 0, len(order.Items))
	for _, item := range order.Items {
		items = append(items, orderItemDTO{
			ProductID:       item.ProductID,
			ProductName:     item.ProductName,
			ImageURL:        item.ImageURL,
			SpecText:        item.SpecText,
			UnitPriceCents:  item.UnitPriceCents,
			Qty:             item.Qty,
			LineAmountCents: item.LineAmountCents,
		})
	}
	return orderDTO{
		ID:               order.ID,
		OrderNo:          order.OrderNo,
		Status:           order.Status,
		FulfillmentMode:  order.FulfillmentMode,
		TimeMode:         order.TimeMode,
		ExpectedStartAt:  order.ExpectedStartAt.Format(clockLayout),
		ExpectedEndAt:    order.ExpectedEndAt.Format(clockLayout),
		PickupCode:       order.PickupCode,
		BusinessDate:     order.BusinessDate,
		MerchantID:       order.MerchantID,
		MerchantName:     order.MerchantName,
		StoreID:          order.StoreID,
		StoreName:        order.StoreName,
		StoreAddress:     order.StoreAddress,
		CustomerName:     order.CustomerName,
		CustomerPhone:    order.CustomerPhone,
		ContactName:      order.ContactName,
		ContactPhone:     order.ContactPhone,
		AddressDetail:    order.AddressDetail,
		Note:             order.Note,
		ItemsAmountCents: order.ItemsAmountCents,
		DeliveryFeeCents: order.DeliveryFeeCents,
		TotalAmountCents: order.TotalAmountCents,
		CreatedAt:        order.CreatedAt.Format(time.DateTime),
		Items:            items,
	}
}

// CreateOrder 提交订单并由服务端重算金额。
func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	customerID, err := customerIDFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var in CreateOrderInput
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Fail(w, err)
		return
	}
	order, err := h.svc.CreateOrder(r.Context(), customerID, in)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.Created(w, toOrderDTO(order))
}

// GetOrder 返回当前顾客的订单详情，用于下单后的进度页。
func (h *Handler) GetOrder(w http.ResponseWriter, r *http.Request) {
	customerID, err := customerIDFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	orderID, err := pathID(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	order, err := h.svc.GetCustomerOrder(r.Context(), customerID, orderID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, toOrderDTO(order))
}

// ListCustomerOrders 返回当前顾客的订单列表。
func (h *Handler) ListCustomerOrders(w http.ResponseWriter, r *http.Request) {
	customerID, err := customerIDFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	pagination, err := httpx.ParsePagination(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	orders, total, err := h.svc.ListCustomerOrders(r.Context(), customerID, pagination.Page, pagination.PageSize)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	list := make([]orderDTO, 0, len(orders))
	for _, order := range orders {
		list = append(list, toOrderDTO(order))
	}
	httpx.OK(w, httpx.PageData{
		List:     list,
		Total:    total,
		Page:     pagination.Page,
		PageSize: pagination.PageSize,
	})
}

// CancelOrder 顾客取消待接单订单。
func (h *Handler) CancelOrder(w http.ResponseWriter, r *http.Request) {
	customerID, err := customerIDFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	orderID, err := pathID(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	order, err := h.svc.CancelCustomerOrder(r.Context(), customerID, orderID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, toOrderDTO(order))
}

func merchantContext(r *http.Request) (merchantID, adminUserID uint64, err error) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok || claims.MerchantID == nil {
		return 0, 0, apperr.Unauthorized("请先登录")
	}
	return *claims.MerchantID, claims.AdminUserID, nil
}

type merchantOrderListDTO struct {
	List         []orderDTO `json:"list"`
	Total        int64      `json:"total"`
	Page         int        `json:"page"`
	PageSize     int        `json:"page_size"`
	PendingCount int64      `json:"pending_count"`
}

// ListMerchantOrders 分页查询本商家订单并返回待接单数。
func (h *Handler) ListMerchantOrders(w http.ResponseWriter, r *http.Request) {
	merchantID, _, err := merchantContext(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	pagination, err := httpx.ParsePagination(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	q := r.URL.Query()
	orders, total, pendingCount, err := h.svc.ListMerchantOrders(r.Context(), merchantID, MerchantOrderListInput{
		Status:   q.Get("status"),
		Keyword:  q.Get("keyword"),
		Page:     pagination.Page,
		PageSize: pagination.PageSize,
	})
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	list := make([]orderDTO, 0, len(orders))
	for _, order := range orders {
		list = append(list, toOrderDTO(order))
	}
	httpx.OK(w, merchantOrderListDTO{
		List:         list,
		Total:        total,
		Page:         pagination.Page,
		PageSize:     pagination.PageSize,
		PendingCount: pendingCount,
	})
}

// GetMerchantOrder 返回本商家一笔订单的详情。
func (h *Handler) GetMerchantOrder(w http.ResponseWriter, r *http.Request) {
	merchantID, _, err := merchantContext(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	orderID, err := pathID(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	order, err := h.svc.GetMerchantOrder(r.Context(), merchantID, orderID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, toOrderDTO(order))
}

type orderActionRequest struct {
	Action string `json:"action"`
}

// ChangeOrderStatus 推进或拒绝本商家订单。
func (h *Handler) ChangeOrderStatus(w http.ResponseWriter, r *http.Request) {
	merchantID, adminUserID, err := merchantContext(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	orderID, err := pathID(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req orderActionRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	order, err := h.svc.ChangeOrderStatus(r.Context(), merchantID, orderID, req.Action, adminUserID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, toOrderDTO(order))
}

func parseOptionalMerchantID(raw string) (*uint64, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return nil, nil
	}
	id, err := strconv.ParseUint(value, 10, 64)
	if err != nil || id == 0 {
		return nil, apperr.Invalid("商家 ID 无效")
	}
	return &id, nil
}

// ListAdminOrders 平台管理员跨商家查询订单列表。
func (h *Handler) ListAdminOrders(w http.ResponseWriter, r *http.Request) {
	pagination, err := httpx.ParsePagination(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	q := r.URL.Query()
	merchantID, err := parseOptionalMerchantID(q.Get("merchant_id"))
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	orders, total, err := h.svc.ListPlatformOrders(r.Context(), PlatformOrderListInput{
		Status:     q.Get("status"),
		MerchantID: merchantID,
		Keyword:    q.Get("keyword"),
		Page:       pagination.Page,
		PageSize:   pagination.PageSize,
	})
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	list := make([]orderDTO, 0, len(orders))
	for _, order := range orders {
		list = append(list, toOrderDTO(order))
	}
	httpx.OK(w, httpx.PageData{
		List:     list,
		Total:    total,
		Page:     pagination.Page,
		PageSize: pagination.PageSize,
	})
}

// GetAdminOrder 平台管理员只读查看任意订单详情。
func (h *Handler) GetAdminOrder(w http.ResponseWriter, r *http.Request) {
	orderID, err := pathID(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	order, err := h.svc.GetPlatformOrder(r.Context(), orderID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, toOrderDTO(order))
}
