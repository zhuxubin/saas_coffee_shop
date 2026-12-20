package ordering

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"doppio/server/internal/apperr"
	"doppio/server/internal/database"
	"doppio/server/internal/module/account"
	"doppio/server/internal/module/catalog"
	"doppio/server/internal/module/merchant"
	"doppio/server/internal/module/shared/event"
	"doppio/server/internal/module/shared/statscache"
	"doppio/server/internal/txctx"

	"github.com/zeromicro/go-zero/core/stores/redis"
)

const (
	StatusPendingAccept = "pending_accept"
	StatusPreparing     = "preparing"
	StatusReady         = "ready"
	StatusDelivering    = "delivering"
	StatusCompleted     = "completed"
	StatusCancelled     = "cancelled"

	ModePickup   = "pickup"
	ModeDelivery = "delivery"

	TimeModeASAP     = "asap"
	TimeModeReserved = "reserved"

	clockLayout = "2006-01-02 15:04:05"
	dateLayout  = "2006-01-02"
)

var shanghai = time.FixedZone("Asia/Shanghai", 8*3600)

type StoreProvider interface {
	GetStoreForOrdering(ctx context.Context, storeID uint64) (*merchant.StoreForOrdering, error)
	SearchMerchantIDs(ctx context.Context, keyword string) ([]uint64, error)
}

type ProductProvider interface {
	GetProductForOrder(ctx context.Context, productID uint64) (*catalog.OrderProduct, error)
}

type AddressProvider interface {
	GetAddressForOrder(ctx context.Context, customerID, addressID uint64) (*account.OrderAddress, error)
}

type CustomerProvider interface {
	GetCustomerBrief(ctx context.Context, customerID uint64) (*account.CustomerBrief, error)
	SearchCustomerBriefs(ctx context.Context, keyword string) ([]account.CustomerBrief, error)
}

type Service struct {
	db        *database.DB
	rds       *redis.Redis
	stores    StoreProvider
	products  ProductProvider
	addresses AddressProvider
	customers CustomerProvider
	events    event.Publisher
	now       func() time.Time
}

func NewService(
	db *database.DB,
	rds *redis.Redis,
	stores StoreProvider,
	products ProductProvider,
	addresses AddressProvider,
	customers CustomerProvider,
	events event.Publisher,
) *Service {
	return &Service{
		db:        db,
		rds:       rds,
		stores:    stores,
		products:  products,
		addresses: addresses,
		customers: customers,
		events:    events,
		now:       func() time.Time { return time.Now().In(shanghai) },
	}
}

type Slot struct {
	StartAt time.Time
	EndAt   time.Time
}

type SlotResult struct {
	Date           string
	BusinessDate   string
	Mode           string
	IsOpenNow      bool
	AsapAvailable  bool
	AsapExpectedAt time.Time
	Slots          []Slot
}

// ListSlots 按门店营业时间与当前时间生成可预约时点或 30 分钟时段。
func (s *Service) ListSlots(ctx context.Context, storeID uint64, date, mode string) (*SlotResult, error) {
	date = strings.TrimSpace(date)
	mode = strings.TrimSpace(mode)
	if date == "" {
		date = "today"
	}
	if mode == "" {
		mode = ModePickup
	}
	if date != "today" && date != "tomorrow" {
		return nil, apperr.Invalid("date 仅支持 today 或 tomorrow")
	}
	if mode != ModePickup && mode != ModeDelivery {
		return nil, apperr.Invalid("mode 仅支持 pickup 或 delivery")
	}

	store, err := s.stores.GetStoreForOrdering(ctx, storeID)
	if err != nil {
		return nil, err
	}
	if store.MerchantStatus != merchant.StatusActive {
		return nil, apperr.NotFound("门店不存在或未营业")
	}
	result := computeSlots(store, s.now(), date, mode)
	return &result, nil
}

func computeSlots(store *merchant.StoreForOrdering, now time.Time, date, mode string) SlotResult {
	openMin := parseClockMinutes(store.OpenTime)
	closeMin := parseClockMinutes(store.CloseTime)
	nowMin := now.Hour()*60 + now.Minute()
	isOpenNow := nowMin >= openMin && nowMin < closeMin

	businessDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, shanghai)
	if date == "tomorrow" {
		businessDay = businessDay.AddDate(0, 0, 1)
	}

	result := SlotResult{
		Date:         date,
		BusinessDate: businessDay.Format(dateLayout),
		Mode:         mode,
		IsOpenNow:    isOpenNow,
		Slots:        make([]Slot, 0),
	}

	if date == "today" {
		if mode == ModePickup && isOpenNow && nowMin+15 <= closeMin {
			result.AsapAvailable = true
			result.AsapExpectedAt = now.Truncate(time.Minute).Add(15 * time.Minute)
		}
		if !isOpenNow {
			return result
		}
	}

	startMin := ceil30(openMin) + 30
	if date == "today" {
		startMin = maxInt(ceil30(nowMin)+30, startMin)
	}

	if mode == ModePickup {
		for m := startMin; m <= closeMin; m += 30 {
			point := businessDay.Add(time.Duration(m) * time.Minute)
			result.Slots = append(result.Slots, Slot{StartAt: point, EndAt: point})
		}
		return result
	}
	for m := startMin; m+30 <= closeMin; m += 30 {
		start := businessDay.Add(time.Duration(m) * time.Minute)
		result.Slots = append(result.Slots, Slot{StartAt: start, EndAt: start.Add(30 * time.Minute)})
	}
	return result
}

type CreateOrderItemInput struct {
	ProductID     uint64   `json:"product_id"`
	SpecOptionIDs []uint64 `json:"spec_option_ids"`
	Qty           int      `json:"qty"`
}

type CreateOrderInput struct {
	StoreID                  uint64                 `json:"store_id"`
	FulfillmentMode          string                 `json:"fulfillment_mode"`
	TimeMode                 string                 `json:"time_mode"`
	ExpectedStartAt          string                 `json:"expected_start_at"`
	ExpectedEndAt            string                 `json:"expected_end_at"`
	AddressID                *uint64                `json:"address_id"`
	Note                     string                 `json:"note"`
	ExpectedTotalAmountCents *int64                 `json:"expected_total_amount_cents"`
	Items                    []CreateOrderItemInput `json:"items"`
}

type optionSnapshot struct {
	GroupName       string `json:"group_name"`
	GroupCode       string `json:"group_code"`
	OptionName      string `json:"option_name"`
	PriceDeltaCents int64  `json:"price_delta_cents"`
}

type orderLine struct {
	ProductID       uint64
	ProductName     string
	ImageURL        string
	SpecText        string
	Options         []optionSnapshot
	UnitPriceCents  int64
	Qty             int
	LineAmountCents int64
}

type OrderItem struct {
	ProductID       uint64
	ProductName     string
	ImageURL        string
	SpecText        string
	UnitPriceCents  int64
	Qty             int
	LineAmountCents int64
}

type Order struct {
	ID               uint64
	OrderNo          string
	Status           string
	FulfillmentMode  string
	TimeMode         string
	ExpectedStartAt  time.Time
	ExpectedEndAt    time.Time
	PickupCode       string
	BusinessDate     string
	MerchantID       uint64
	MerchantName     string
	StoreID          uint64
	StoreName        string
	StoreAddress     string
	CustomerID       uint64
	CustomerName     string
	CustomerPhone    string
	ContactName      string
	ContactPhone     string
	AddressDetail    string
	Note             string
	ItemsAmountCents int64
	DeliveryFeeCents int64
	TotalAmountCents int64
	CreatedAt        time.Time
	Items            []OrderItem
}

// CreateOrder 校验门店、商品、规格、时段与地址，服务端重算价格并生成订单、订单行快照与初始状态日志。
func (s *Service) CreateOrder(ctx context.Context, customerID uint64, in CreateOrderInput) (*Order, error) {
	in.FulfillmentMode = strings.TrimSpace(in.FulfillmentMode)
	in.TimeMode = strings.TrimSpace(in.TimeMode)
	in.ExpectedStartAt = strings.TrimSpace(in.ExpectedStartAt)
	in.ExpectedEndAt = strings.TrimSpace(in.ExpectedEndAt)
	in.Note = strings.TrimSpace(in.Note)

	if in.StoreID == 0 {
		return nil, apperr.Invalid("请选择门店")
	}
	if in.FulfillmentMode != ModePickup && in.FulfillmentMode != ModeDelivery {
		return nil, apperr.Invalid("履约方式无效")
	}
	if in.TimeMode != TimeModeASAP && in.TimeMode != TimeModeReserved {
		return nil, apperr.Invalid("取餐时间方式无效")
	}
	if in.FulfillmentMode == ModeDelivery && in.TimeMode == TimeModeASAP {
		return nil, apperr.Invalid("预约配送仅支持选择送达时段")
	}
	if utf8.RuneCountInString(in.Note) > 64 {
		return nil, apperr.Invalid("订单备注不能超过 64 个字")
	}
	if len(in.Items) == 0 {
		return nil, apperr.Invalid("购物袋不能为空")
	}
	if len(in.Items) > 30 {
		return nil, apperr.Invalid("单次最多提交 30 个订单行")
	}
	for _, item := range in.Items {
		if item.ProductID == 0 {
			return nil, apperr.Invalid("商品无效，请刷新购物袋")
		}
		if item.Qty < 1 || item.Qty > 99 {
			return nil, apperr.Invalid("商品数量需在 1-99 之间")
		}
	}

	store, err := s.stores.GetStoreForOrdering(ctx, in.StoreID)
	if err != nil {
		return nil, err
	}
	if store.MerchantStatus != merchant.StatusActive {
		return nil, apperr.Conflict("门店已停止营业，请刷新购物袋")
	}

	var contactName, contactPhone, addressDetail string
	if in.FulfillmentMode == ModeDelivery {
		if in.AddressID == nil || *in.AddressID == 0 {
			return nil, apperr.Invalid("请选择收货地址")
		}
		address, err := s.addresses.GetAddressForOrder(ctx, customerID, *in.AddressID)
		if err != nil {
			return nil, err
		}
		contactName, contactPhone, addressDetail = address.ContactName, address.ContactPhone, address.DetailAddress
	}

	now := s.now()
	businessDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, shanghai)
	expectedStart, expectedEnd, err := s.resolveExpectedTime(store, now, in)
	if err != nil {
		return nil, err
	}

	lines := make([]orderLine, 0, len(in.Items))
	var itemsAmount int64
	for _, item := range in.Items {
		product, err := s.products.GetProductForOrder(ctx, item.ProductID)
		if err != nil {
			return nil, err
		}
		if product.StoreID != store.StoreID || product.MerchantID != store.MerchantID {
			return nil, apperr.Conflict("商品已不属于当前门店，请刷新购物袋")
		}
		if product.Status != catalog.ProductStatusOnSale {
			return nil, apperr.Conflict(fmt.Sprintf("商品「%s」已下架，请刷新购物袋", product.Name))
		}
		line, err := buildOrderLine(product, item)
		if err != nil {
			return nil, err
		}
		itemsAmount += line.LineAmountCents
		lines = append(lines, *line)
	}

	var deliveryFee int64
	if in.FulfillmentMode == ModeDelivery {
		deliveryFee = store.DeliveryFeeCents
	}
	totalAmount := itemsAmount + deliveryFee
	if in.ExpectedTotalAmountCents != nil && *in.ExpectedTotalAmountCents != totalAmount {
		return nil, apperr.Conflict("商品价格或配送费已更新，请刷新购物袋")
	}

	dateKey := businessDate.Format("20060102")
	orderSeq, err := s.nextSequence(ctx, "order_no:"+dateKey)
	if err != nil {
		return nil, err
	}
	orderNo := fmt.Sprintf("%s%06d", dateKey, orderSeq)

	codePrefix := "A"
	if in.FulfillmentMode == ModeDelivery {
		codePrefix = "D"
	}
	codeSeq, err := s.nextSequence(ctx, fmt.Sprintf("pickup_code:%d:%s", store.StoreID, dateKey))
	if err != nil {
		return nil, err
	}
	pickupCode := fmt.Sprintf("%s%03d", codePrefix, codeSeq)

	var orderID uint64
	err = s.db.Transact(ctx, func(txCtx context.Context) error {
		db := txctx.From(txCtx, s.db.DB)
		res, err := db.ExecContext(txCtx,
			`INSERT INTO orders (order_no, merchant_id, store_id, customer_id, fulfillment_mode, status, time_mode,
			 expected_start_at, expected_end_at, pickup_code, business_date, contact_name, contact_phone, address_detail,
			 note, items_amount_cents, delivery_fee_cents, total_amount_cents, pay_status)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'unpaid')`,
			orderNo, store.MerchantID, store.StoreID, customerID, in.FulfillmentMode, StatusPendingAccept, in.TimeMode,
			expectedStart, expectedEnd, pickupCode, businessDate.Format(dateLayout),
			contactName, contactPhone, addressDetail, in.Note, itemsAmount, deliveryFee, totalAmount)
		if err != nil {
			return err
		}
		lastID, err := res.LastInsertId()
		if err != nil {
			return err
		}
		orderID = uint64(lastID)

		for _, line := range lines {
			snapshot, err := json.Marshal(line.Options)
			if err != nil {
				return err
			}
			if _, err := db.ExecContext(txCtx,
				`INSERT INTO order_items (order_id, merchant_id, store_id, product_id, product_name, image_url,
				 spec_text, options_snapshot, unit_price_cents, qty, line_amount_cents)
				 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				orderID, store.MerchantID, store.StoreID, line.ProductID, line.ProductName, line.ImageURL,
				line.SpecText, string(snapshot), line.UnitPriceCents, line.Qty, line.LineAmountCents); err != nil {
				return err
			}
		}

		_, err = db.ExecContext(txCtx,
			`INSERT INTO order_status_logs (order_id, from_status, to_status, operator_type, operator_id, remark)
			 VALUES (?, '', ?, 'customer', ?, '提交订单')`,
			orderID, StatusPendingAccept, customerID)
		return err
	})
	if err != nil {
		return nil, err
	}

	if s.events != nil {
		s.events.OrderCreated(ctx, event.OrderCreated{
			OrderID:    orderID,
			OrderNo:    orderNo,
			MerchantID: store.MerchantID,
			StoreID:    store.StoreID,
			CustomerID: customerID,
		})
	}
	statscache.Invalidate(ctx, s.rds, store.MerchantID, s.now())
	return s.GetCustomerOrder(ctx, customerID, orderID)
}

// GetCustomerOrder 返回当前顾客的一笔订单详情（含订单行快照与门店信息）。
func (s *Service) GetCustomerOrder(ctx context.Context, customerID, orderID uint64) (*Order, error) {
	return s.findOrder(ctx, "id = ? AND customer_id = ?", orderID, customerID)
}

type rowScanner interface {
	Scan(dest ...any) error
}

const orderSelectColumns = `id, order_no, status, fulfillment_mode, time_mode, expected_start_at, expected_end_at,
	pickup_code, business_date, merchant_id, store_id, customer_id, contact_name, contact_phone, address_detail,
	note, items_amount_cents, delivery_fee_cents, total_amount_cents, created_at`

func scanOrder(row rowScanner) (*Order, error) {
	var order Order
	var businessDate time.Time
	if err := row.Scan(
		&order.ID, &order.OrderNo, &order.Status, &order.FulfillmentMode, &order.TimeMode,
		&order.ExpectedStartAt, &order.ExpectedEndAt, &order.PickupCode, &businessDate,
		&order.MerchantID, &order.StoreID, &order.CustomerID, &order.ContactName, &order.ContactPhone, &order.AddressDetail,
		&order.Note, &order.ItemsAmountCents, &order.DeliveryFeeCents, &order.TotalAmountCents, &order.CreatedAt,
	); err != nil {
		return nil, err
	}
	order.BusinessDate = businessDate.Format(dateLayout)
	return &order, nil
}

func (s *Service) findOrder(ctx context.Context, where string, args ...any) (*Order, error) {
	db := txctx.From(ctx, s.db.DB)
	order, err := scanOrder(db.QueryRowContext(ctx, "SELECT "+orderSelectColumns+" FROM orders WHERE "+where, args...))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.NotFound("订单不存在")
	}
	if err != nil {
		return nil, err
	}
	if err := s.fillOrderDetails(ctx, order); err != nil {
		return nil, err
	}
	return order, nil
}

func (s *Service) fillOrderDetails(ctx context.Context, order *Order) error {
	if store, err := s.stores.GetStoreForOrdering(ctx, order.StoreID); err == nil {
		order.MerchantName = store.MerchantName
		order.StoreName = store.StoreName
		order.StoreAddress = store.Address
	} else if _, ok := apperr.As(err); !ok {
		return err
	}
	if s.customers != nil {
		if brief, err := s.customers.GetCustomerBrief(ctx, order.CustomerID); err == nil {
			order.CustomerName = brief.Name
			order.CustomerPhone = brief.Phone
		} else if _, ok := apperr.As(err); !ok {
			return err
		}
	}
	items, err := s.loadOrderItems(ctx, order.ID)
	if err != nil {
		return err
	}
	order.Items = items
	return nil
}

func (s *Service) loadOrderItems(ctx context.Context, orderID uint64) ([]OrderItem, error) {
	db := txctx.From(ctx, s.db.DB)
	rows, err := db.QueryContext(ctx,
		`SELECT product_id, product_name, image_url, spec_text, unit_price_cents, qty, line_amount_cents
		 FROM order_items WHERE order_id = ? ORDER BY id ASC`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]OrderItem, 0)
	for rows.Next() {
		var item OrderItem
		if err := rows.Scan(&item.ProductID, &item.ProductName, &item.ImageURL, &item.SpecText,
			&item.UnitPriceCents, &item.Qty, &item.LineAmountCents); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (s *Service) resolveExpectedTime(store *merchant.StoreForOrdering, now time.Time, in CreateOrderInput) (time.Time, time.Time, error) {
	if in.TimeMode == TimeModeASAP {
		openMin := parseClockMinutes(store.OpenTime)
		closeMin := parseClockMinutes(store.CloseTime)
		nowMin := now.Hour()*60 + now.Minute()
		if nowMin < openMin || nowMin >= closeMin || nowMin+15 > closeMin {
			return time.Time{}, time.Time{}, apperr.Conflict("当前不在营业时间或已无法尽快取餐，请选择预约时段")
		}
		start := now.Truncate(time.Minute).Add(15 * time.Minute)
		return start, start, nil
	}

	start, err := time.ParseInLocation(clockLayout, in.ExpectedStartAt, shanghai)
	if err != nil {
		return time.Time{}, time.Time{}, apperr.Invalid("预约时间格式错误，请重新选择时段")
	}
	end := start
	if in.FulfillmentMode == ModeDelivery {
		if in.ExpectedEndAt == "" {
			return time.Time{}, time.Time{}, apperr.Invalid("请选择送达时段")
		}
		end, err = time.ParseInLocation(clockLayout, in.ExpectedEndAt, shanghai)
		if err != nil {
			return time.Time{}, time.Time{}, apperr.Invalid("预约时间格式错误，请重新选择时段")
		}
	} else if in.ExpectedEndAt != "" {
		parsedEnd, err := time.ParseInLocation(clockLayout, in.ExpectedEndAt, shanghai)
		if err != nil || !parsedEnd.Equal(start) {
			return time.Time{}, time.Time{}, apperr.Invalid("预约时间格式错误，请重新选择时段")
		}
	}

	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, shanghai)
	tomorrow := today.AddDate(0, 0, 1)
	startDay := time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, shanghai)
	var dateParam string
	switch {
	case startDay.Equal(today):
		dateParam = "today"
	case startDay.Equal(tomorrow):
		dateParam = "tomorrow"
	default:
		return time.Time{}, time.Time{}, apperr.Conflict("所选时段已失效，请重新选择")
	}

	available := computeSlots(store, now, dateParam, in.FulfillmentMode)
	for _, slot := range available.Slots {
		if slot.StartAt.Equal(start) && slot.EndAt.Equal(end) {
			return slot.StartAt, slot.EndAt, nil
		}
	}
	return time.Time{}, time.Time{}, apperr.Conflict("所选时段已失效，请重新选择")
}

func buildOrderLine(product *catalog.OrderProduct, item CreateOrderItemInput) (*orderLine, error) {
	type optionEntry struct {
		group  catalog.SpecGroup
		option catalog.SpecOption
	}
	optionIndex := make(map[uint64]optionEntry)
	for _, group := range product.SpecGroups {
		for _, option := range group.Options {
			optionIndex[option.ID] = optionEntry{group: group, option: option}
		}
	}

	selected := make(map[uint64]bool, len(item.SpecOptionIDs))
	for _, id := range item.SpecOptionIDs {
		if id == 0 {
			return nil, apperr.Invalid("规格选项无效，请刷新购物袋")
		}
		if selected[id] {
			return nil, apperr.Invalid("规格选项重复，请刷新购物袋")
		}
		selected[id] = true
		if _, ok := optionIndex[id]; !ok {
			return nil, apperr.Invalid("规格选项无效，请刷新购物袋")
		}
	}

	groupCounts := make(map[uint64]int)
	for id := range selected {
		entry := optionIndex[id]
		applicable := entry.option.ApplicableTemperature
		if applicable != "" && applicable != "any" && product.TemperatureType != "both" && applicable != product.TemperatureType {
			return nil, apperr.Invalid("规格选项与商品温度不匹配，请刷新购物袋")
		}
		groupCounts[entry.group.ID]++
	}

	unitPrice := product.BasePriceCents
	specParts := make([]string, 0)
	snapshots := make([]optionSnapshot, 0)
	for _, group := range product.SpecGroups {
		count := groupCounts[group.ID]
		if group.SelectType == "single" {
			if count > 1 {
				return nil, apperr.Invalid(fmt.Sprintf("「%s」只能选择一项，请刷新购物袋", group.Name))
			}
			if group.Required && count == 0 {
				return nil, apperr.Invalid(fmt.Sprintf("请选择%s", group.Name))
			}
		} else if group.SelectType == "multi" && group.Required && count == 0 {
			return nil, apperr.Invalid(fmt.Sprintf("请选择%s", group.Name))
		}
		for _, option := range group.Options {
			if !selected[option.ID] {
				continue
			}
			unitPrice += option.PriceDeltaCents
			specParts = append(specParts, option.Name)
			snapshots = append(snapshots, optionSnapshot{
				GroupName:       group.Name,
				GroupCode:       group.Code,
				OptionName:      option.Name,
				PriceDeltaCents: option.PriceDeltaCents,
			})
		}
	}

	qty := int64(item.Qty)
	return &orderLine{
		ProductID:       product.ID,
		ProductName:     product.Name,
		ImageURL:        product.ImageURL,
		SpecText:        strings.Join(specParts, " · "),
		Options:         snapshots,
		UnitPriceCents:  unitPrice,
		Qty:             item.Qty,
		LineAmountCents: unitPrice * qty,
	}, nil
}

func (s *Service) nextSequence(ctx context.Context, key string) (int64, error) {
	seq, err := s.rds.IncrCtx(ctx, key)
	if err != nil {
		return 0, apperr.Internal("生成订单编号失败", err)
	}
	if seq == 1 {
		_ = s.rds.ExpireCtx(ctx, key, 48*3600)
	}
	return seq, nil
}

func parseClockMinutes(clock string) int {
	var hour, minute int
	_, _ = fmt.Sscanf(clock, "%d:%d", &hour, &minute)
	return hour*60 + minute
}

func ceil30(minutes int) int {
	return ((minutes + 29) / 30) * 30
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
