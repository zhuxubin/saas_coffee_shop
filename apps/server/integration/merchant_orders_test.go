package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

type merchantOrderData struct {
	ID               uint64          `json:"id"`
	OrderNo          string          `json:"order_no"`
	Status           string          `json:"status"`
	FulfillmentMode  string          `json:"fulfillment_mode"`
	TimeMode         string          `json:"time_mode"`
	ExpectedStartAt  string          `json:"expected_start_at"`
	ExpectedEndAt    string          `json:"expected_end_at"`
	PickupCode       string          `json:"pickup_code"`
	BusinessDate     string          `json:"business_date"`
	MerchantID       uint64          `json:"merchant_id"`
	MerchantName     string          `json:"merchant_name"`
	StoreID          uint64          `json:"store_id"`
	StoreName        string          `json:"store_name"`
	StoreAddress     string          `json:"store_address"`
	CustomerName     string          `json:"customer_name"`
	CustomerPhone    string          `json:"customer_phone"`
	ContactName      string          `json:"contact_name"`
	ContactPhone     string          `json:"contact_phone"`
	AddressDetail    string          `json:"address_detail"`
	Note             string          `json:"note"`
	ItemsAmountCents int64           `json:"items_amount_cents"`
	DeliveryFeeCents int64           `json:"delivery_fee_cents"`
	TotalAmountCents int64           `json:"total_amount_cents"`
	CreatedAt        string          `json:"created_at"`
	Items            []orderItemData `json:"items"`
}

type merchantOrderListData struct {
	List         []merchantOrderData `json:"list"`
	Total        int64               `json:"total"`
	Page         int                 `json:"page"`
	PageSize     int                 `json:"page_size"`
	PendingCount int64               `json:"pending_count"`
}

func decodeMerchantOrder(t *testing.T, env envelope) merchantOrderData {
	t.Helper()
	var data merchantOrderData
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatalf("decode merchant order: %v\ndata=%s", err, string(env.Data))
	}
	return data
}

func listMerchantOrders(t *testing.T, token, query string) (int, envelope, merchantOrderListData) {
	t.Helper()
	status, env := requestJSON(t, http.MethodGet, "/api/merchant/v1/orders"+query, token, nil)
	var data merchantOrderListData
	if status == http.StatusOK {
		if err := json.Unmarshal(env.Data, &data); err != nil {
			t.Fatalf("decode merchant orders: %v\ndata=%s", err, string(env.Data))
		}
	}
	return status, env, data
}

func merchantOrderAction(t *testing.T, token string, orderID uint64, action string) (int, envelope) {
	t.Helper()
	return requestJSON(t, http.MethodPost, fmt.Sprintf("/api/merchant/v1/orders/%d/actions", orderID),
		token, map[string]string{"action": action})
}

func merchantOrderPath(orderID uint64) string {
	return fmt.Sprintf("/api/merchant/v1/orders/%d", orderID)
}

func setupMerchantWithProducts(t *testing.T, adminToken, owner, merchantName, storeName string, fee int64) (createMerchantData, string, productItem, productItem) {
	t.Helper()
	payload := sampleMerchantPayload(owner)
	payload.Name, payload.ContactName, payload.StoreName, payload.StoreAddress = merchantName, "林屿", storeName, "愚园路 168 号 1 层 A 室"
	payload.OpenTime, payload.CloseTime = "00:00", "23:59"
	payload.DeliveryFeeCents = fee
	merchant := createApprovedMerchant(t, adminToken, payload)
	token := loginMerchant(t, owner, "secret123")
	_, _, cats := listCategories(t, token)
	createProduct := func(name, flavor string, categoryID uint64, price int64, temp string) productItem {
		status, env := requestJSON(t, http.MethodPost, "/api/merchant/v1/products", token,
			productPayload(name, flavor, categoryID, price, temp))
		if status != http.StatusCreated || env.Code != 0 {
			t.Fatalf("create %s failed: %d/%d (%s)", name, status, env.Code, env.Message)
		}
		return decodeProduct(t, env)
	}
	hotLatte := createProduct("燕麦拿铁", "燕麦奶 · 双份浓缩", cats.List[0].ID, 2800, "hot")
	coldAmericano := createProduct("柚香冰美式", "西柚 · 中浅烘焙", cats.List[1].ID, 2400, "cold")
	return merchant, token, hotLatte, coldAmericano
}

func createTestPickupOrder(t *testing.T, token string, storeID uint64, product productItem, optionIDs []uint64, note string) merchantOrderData {
	t.Helper()
	_, _, slots := fetchSlots(t, storeID, "tomorrow", "pickup")
	if len(slots.Slots) == 0 {
		t.Fatalf("no pickup slots for store %d", storeID)
	}
	slot := slots.Slots[0]
	status, env := createOrder(t, token, map[string]any{
		"store_id":                    storeID,
		"fulfillment_mode":            "pickup",
		"time_mode":                   "reserved",
		"expected_start_at":           slot.StartAt,
		"expected_end_at":             slot.EndAt,
		"note":                        note,
		"expected_total_amount_cents": product.BasePriceCents,
		"items": []map[string]any{
			{"product_id": product.ID, "spec_option_ids": optionIDs, "qty": 1},
		},
	})
	if status != http.StatusCreated || env.Code != 0 {
		t.Fatalf("create pickup order failed: %d/%d (%s)", status, env.Code, env.Message)
	}
	order := decodeOrder(t, env)
	return merchantOrderData{
		ID: order.ID, OrderNo: order.OrderNo, Status: order.Status,
		FulfillmentMode: order.FulfillmentMode, TimeMode: order.TimeMode,
		ExpectedStartAt: order.ExpectedStartAt, ExpectedEndAt: order.ExpectedEndAt,
		PickupCode: order.PickupCode, BusinessDate: order.BusinessDate,
		MerchantID: order.MerchantID, StoreID: order.StoreID,
		ContactName: order.ContactName, ContactPhone: order.ContactPhone,
		AddressDetail: order.AddressDetail, Note: order.Note,
		ItemsAmountCents: order.ItemsAmountCents, DeliveryFeeCents: order.DeliveryFeeCents,
		TotalAmountCents: order.TotalAmountCents, CreatedAt: order.CreatedAt,
		Items: order.Items,
	}
}

func createTestDeliveryOrder(t *testing.T, token string, storeID uint64, product productItem, optionIDs []uint64, addressID uint64, fee int64) merchantOrderData {
	t.Helper()
	_, _, slots := fetchSlots(t, storeID, "tomorrow", "delivery")
	if len(slots.Slots) == 0 {
		t.Fatalf("no delivery slots for store %d", storeID)
	}
	slot := slots.Slots[0]
	status, env := createOrder(t, token, map[string]any{
		"store_id":                    storeID,
		"fulfillment_mode":            "delivery",
		"time_mode":                   "reserved",
		"expected_start_at":           slot.StartAt,
		"expected_end_at":             slot.EndAt,
		"address_id":                  addressID,
		"expected_total_amount_cents": product.BasePriceCents + fee,
		"items": []map[string]any{
			{"product_id": product.ID, "spec_option_ids": optionIDs, "qty": 1},
		},
	})
	if status != http.StatusCreated || env.Code != 0 {
		t.Fatalf("create delivery order failed: %d/%d (%s)", status, env.Code, env.Message)
	}
	order := decodeOrder(t, env)
	return merchantOrderData{
		ID: order.ID, OrderNo: order.OrderNo, Status: order.Status,
		FulfillmentMode: order.FulfillmentMode, TimeMode: order.TimeMode,
		ExpectedStartAt: order.ExpectedStartAt, ExpectedEndAt: order.ExpectedEndAt,
		PickupCode: order.PickupCode, BusinessDate: order.BusinessDate,
		MerchantID: order.MerchantID, StoreID: order.StoreID,
		ContactName: order.ContactName, ContactPhone: order.ContactPhone,
		AddressDetail: order.AddressDetail, Note: order.Note,
		ItemsAmountCents: order.ItemsAmountCents, DeliveryFeeCents: order.DeliveryFeeCents,
		TotalAmountCents: order.TotalAmountCents, CreatedAt: order.CreatedAt,
		Items: order.Items,
	}
}

type statusLogRow struct {
	FromStatus   string
	ToStatus     string
	OperatorType string
	OperatorID   uint64
	Remark       string
}

func loadOrderStatusLogs(t *testing.T, orderID uint64) []statusLogRow {
	t.Helper()
	rows, err := testDB.Query(
		`SELECT from_status, to_status, operator_type, operator_id, remark
		 FROM order_status_logs WHERE order_id = ? ORDER BY id ASC`, orderID)
	if err != nil {
		t.Fatalf("query status logs: %v", err)
	}
	defer rows.Close()
	logs := make([]statusLogRow, 0)
	for rows.Next() {
		var log statusLogRow
		if err := rows.Scan(&log.FromStatus, &log.ToStatus, &log.OperatorType, &log.OperatorID, &log.Remark); err != nil {
			t.Fatalf("scan status log: %v", err)
		}
		logs = append(logs, log)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate status logs: %v", err)
	}
	return logs
}

func TestMerchantOrderListAndDetail(t *testing.T) {
	resetData(t)
	adminToken := loginPlatformAdmin(t)

	merchantA, tokenA, latteA, americanoA := setupMerchantWithProducts(t, adminToken, "orders_owner_a", "拾光咖啡", "静安寺店", 400)
	merchantB, tokenB, matchaB, _ := setupMerchantWithProducts(t, adminToken, "orders_owner_b", "山野制所", "愚园路店", 500)
	latteOpts := optionIDMap(t, latteA.ID)
	americanoOpts := optionIDMap(t, americanoA.ID)
	matchaOpts := optionIDMap(t, matchaB.ID)

	customer1Token, customer1ID := loginTestCustomer(t, uniquePhone())
	customer2Token, customer2ID := loginTestCustomer(t, uniquePhone())
	if _, err := testDB.Exec(`UPDATE customers SET name = ? WHERE id = ?`, "林屿", customer1ID); err != nil {
		t.Fatalf("set customer1 name: %v", err)
	}
	if _, err := testDB.Exec(`UPDATE customers SET name = ? WHERE id = ?`, "方晓", customer2ID); err != nil {
		t.Fatalf("set customer2 name: %v", err)
	}
	var phone1, phone2 string
	if err := testDB.QueryRow(`SELECT phone FROM customers WHERE id = ?`, customer1ID).Scan(&phone1); err != nil {
		t.Fatalf("query phone1: %v", err)
	}
	if err := testDB.QueryRow(`SELECT phone FROM customers WHERE id = ?`, customer2ID).Scan(&phone2); err != nil {
		t.Fatalf("query phone2: %v", err)
	}

	status, env := createAddress(t, customer1Token, "林屿", "13800001111", "愚园路 168 号 1 层", true)
	if status != http.StatusCreated || env.Code != 0 {
		t.Fatalf("create address failed: %d/%d (%s)", status, env.Code, env.Message)
	}
	address1 := decodeAddress(t, env)

	pickupA1 := createTestPickupOrder(t, customer1Token, merchantA.StoreID, latteA,
		[]uint64{latteOpts["中杯"], latteOpts["热"]}, "少糖")
	deliveryA2 := createTestDeliveryOrder(t, customer1Token, merchantA.StoreID, americanoA,
		[]uint64{americanoOpts["中杯"], americanoOpts["正常冰"]}, address1.ID, 400)
	pickupA3 := createTestPickupOrder(t, customer2Token, merchantA.StoreID, latteA,
		[]uint64{latteOpts["中杯"], latteOpts["热"]}, "")
	orderB := createTestPickupOrder(t, customer2Token, merchantB.StoreID, matchaB,
		[]uint64{matchaOpts["中杯"], matchaOpts["热"]}, "")

	t.Run("merchant order endpoints require merchant token", func(t *testing.T) {
		if status, env, _ := listMerchantOrders(t, "", ""); status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("anonymous list want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env, _ := listMerchantOrders(t, customer1Token, ""); status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("customer token want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env, _ := listMerchantOrders(t, adminToken, ""); status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("admin token on merchant orders want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := requestJSON(t, http.MethodGet, merchantOrderPath(pickupA1.ID), "", nil); status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("anonymous detail want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := merchantOrderAction(t, "", pickupA1.ID, "accept"); status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("anonymous action want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := merchantOrderAction(t, customer1Token, pickupA1.ID, "accept"); status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("customer token action want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}
	})

	t.Run("list returns merchant orders with pending count and full summary", func(t *testing.T) {
		status, env, data := listMerchantOrders(t, tokenA, "")
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("list failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		if data.Total != 3 || len(data.List) != 3 || data.PendingCount != 3 {
			t.Fatalf("want 3 orders and pending_count 3, got total=%d len=%d pending=%d",
				data.Total, len(data.List), data.PendingCount)
		}
		if data.Page != 1 || data.PageSize != 10 {
			t.Fatalf("unexpected pagination defaults: %+v", data)
		}
		if data.List[0].ID != pickupA3.ID || data.List[1].ID != deliveryA2.ID || data.List[2].ID != pickupA1.ID {
			t.Fatalf("orders should be newest first: %v %v %v", data.List[0].ID, data.List[1].ID, data.List[2].ID)
		}

		first := data.List[0]
		if first.OrderNo != pickupA3.OrderNo || first.Status != "pending_accept" || first.FulfillmentMode != "pickup" ||
			first.MerchantName != "拾光咖啡" || first.StoreName != "静安寺店" ||
			first.CustomerName != "方晓" || first.CustomerPhone != phone2 ||
			first.ItemsAmountCents != 2800 || first.DeliveryFeeCents != 0 || first.TotalAmountCents != 2800 ||
			len(first.Items) != 1 || first.Items[0].ProductName != "燕麦拿铁" ||
			first.Items[0].SpecText != "中杯 · 热" {
			t.Fatalf("unexpected first order: %+v", first)
		}
		if first.PickupCode == "" || first.PickupCode[0] != 'A' {
			t.Fatalf("pickup order should have A code: %q", first.PickupCode)
		}

		delivery := data.List[1]
		if delivery.OrderNo != deliveryA2.OrderNo || delivery.FulfillmentMode != "delivery" ||
			delivery.CustomerName != "林屿" || delivery.CustomerPhone != phone1 ||
			delivery.ContactName != "林屿" || delivery.ContactPhone != "13800001111" ||
			delivery.AddressDetail != "愚园路 168 号 1 层" ||
			delivery.ItemsAmountCents != 2400 || delivery.DeliveryFeeCents != 400 || delivery.TotalAmountCents != 2800 ||
			delivery.Items[0].ProductName != "柚香冰美式" || delivery.Items[0].SpecText != "中杯 · 正常冰" {
			t.Fatalf("unexpected delivery order in list: %+v", delivery)
		}

		pickup := data.List[2]
		if pickup.OrderNo != pickupA1.OrderNo || pickup.Note != "少糖" ||
			pickup.ContactName != "" || pickup.AddressDetail != "" ||
			pickup.ExpectedStartAt == "" || pickup.ExpectedEndAt != pickup.ExpectedStartAt {
			t.Fatalf("unexpected pickup order in list: %+v", pickup)
		}

		// 商家 B 只能看到自己的订单
		statusB, envB, dataB := listMerchantOrders(t, tokenB, "")
		if statusB != http.StatusOK || envB.Code != 0 || dataB.Total != 1 || dataB.PendingCount != 1 ||
			len(dataB.List) != 1 || dataB.List[0].ID != orderB.ID || dataB.List[0].MerchantID != merchantB.ID {
			t.Fatalf("merchant B list unexpected: %+v", dataB)
		}
	})

	t.Run("filters and keyword search by order no product and customer", func(t *testing.T) {
		status, env, data := listMerchantOrders(t, tokenA, "?status=pending_accept")
		if status != http.StatusOK || env.Code != 0 || data.Total != 3 || len(data.List) != 3 || data.PendingCount != 3 {
			t.Fatalf("pending filter unexpected: %+v", data)
		}
		status, env, data = listMerchantOrders(t, tokenA, "?status=preparing")
		if status != http.StatusOK || env.Code != 0 || data.Total != 0 || len(data.List) != 0 || data.PendingCount != 3 {
			t.Fatalf("preparing filter should be empty while pending_count stays 3: %+v", data)
		}
		if status, env, _ := listMerchantOrders(t, tokenA, "?status=unknown"); status != http.StatusBadRequest || env.Code != 40000 {
			t.Fatalf("invalid status filter want 400/40000, got %d/%d (%s)", status, env.Code, env.Message)
		}

		// 按订单号搜索
		status, env, data = listMerchantOrders(t, tokenA, "?keyword="+pickupA1.OrderNo)
		if status != http.StatusOK || env.Code != 0 || data.Total != 1 || len(data.List) != 1 || data.List[0].ID != pickupA1.ID {
			t.Fatalf("order no search unexpected: %+v", data)
		}

		// 按商品名搜索：燕麦拿铁命中 pickupA1、pickupA3
		status, env, data = listMerchantOrders(t, tokenA, "?keyword=燕麦")
		if status != http.StatusOK || env.Code != 0 || data.Total != 2 || len(data.List) != 2 {
			t.Fatalf("product search unexpected: %+v", data)
		}
		for _, order := range data.List {
			if order.Items[0].ProductName != "燕麦拿铁" {
				t.Fatalf("product search returned non-matching order: %+v", order)
			}
		}

		// 按顾客手机号与姓名搜索
		status, env, data = listMerchantOrders(t, tokenA, "?keyword="+phone1)
		if status != http.StatusOK || env.Code != 0 || data.Total != 2 {
			t.Fatalf("phone search unexpected: %+v", data)
		}
		for _, order := range data.List {
			if order.CustomerPhone != phone1 {
				t.Fatalf("phone search returned wrong customer: %+v", order)
			}
		}
		status, env, data = listMerchantOrders(t, tokenA, "?keyword=林屿")
		if status != http.StatusOK || env.Code != 0 || data.Total != 2 {
			t.Fatalf("customer name search unexpected: %+v", data)
		}
		status, env, data = listMerchantOrders(t, tokenA, "?keyword=方晓")
		if status != http.StatusOK || env.Code != 0 || data.Total != 1 || data.List[0].ID != pickupA3.ID {
			t.Fatalf("customer2 name search unexpected: %+v", data)
		}

		// 关键字 + 状态组合
		status, env, data = listMerchantOrders(t, tokenA, "?status=preparing&keyword=燕麦")
		if status != http.StatusOK || env.Code != 0 || data.Total != 0 || len(data.List) != 0 {
			t.Fatalf("combined filter should be empty: %+v", data)
		}
		status, env, data = listMerchantOrders(t, tokenA, "?keyword=不存在的关键字")
		if status != http.StatusOK || env.Code != 0 || data.Total != 0 || len(data.List) != 0 {
			t.Fatalf("missing keyword should return empty: %+v", data)
		}
	})

	t.Run("pagination covers all orders without duplicates", func(t *testing.T) {
		status, env, page1 := listMerchantOrders(t, tokenA, "?page=1&page_size=2")
		if status != http.StatusOK || env.Code != 0 || page1.Total != 3 || len(page1.List) != 2 ||
			page1.Page != 1 || page1.PageSize != 2 {
			t.Fatalf("page 1 unexpected: %+v", page1)
		}
		status, env, page2 := listMerchantOrders(t, tokenA, "?page=2&page_size=2")
		if status != http.StatusOK || env.Code != 0 || page2.Total != 3 || len(page2.List) != 1 {
			t.Fatalf("page 2 unexpected: %+v", page2)
		}
		seen := map[uint64]bool{}
		for _, order := range append(page1.List, page2.List...) {
			if seen[order.ID] {
				t.Fatalf("duplicate order across pages: %d", order.ID)
			}
			seen[order.ID] = true
		}
		if len(seen) != 3 {
			t.Fatalf("pagination should cover all 3 orders, got %v", seen)
		}
		if status, env, page3 := listMerchantOrders(t, tokenA, "?page=3&page_size=2"); status != http.StatusOK || env.Code != 0 || len(page3.List) != 0 {
			t.Fatalf("page 3 should be empty: %+v", page3)
		}
	})

	t.Run("detail returns items customer address and note with tenant isolation", func(t *testing.T) {
		status, env := requestJSON(t, http.MethodGet, merchantOrderPath(deliveryA2.ID), tokenA, nil)
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("detail failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		detail := decodeMerchantOrder(t, env)
		if detail.ID != deliveryA2.ID || detail.OrderNo != deliveryA2.OrderNo ||
			detail.MerchantID != merchantA.ID || detail.MerchantName != "拾光咖啡" ||
			detail.StoreName != "静安寺店" || detail.StoreAddress != "愚园路 168 号 1 层 A 室" ||
			detail.CustomerName != "林屿" || detail.CustomerPhone != phone1 ||
			detail.ContactName != "林屿" || detail.ContactPhone != "13800001111" ||
			detail.AddressDetail != "愚园路 168 号 1 层" ||
			detail.ItemsAmountCents != 2400 || detail.DeliveryFeeCents != 400 || detail.TotalAmountCents != 2800 {
			t.Fatalf("unexpected delivery detail: %+v", detail)
		}
		if len(detail.Items) != 1 || detail.Items[0].ProductName != "柚香冰美式" ||
			detail.Items[0].SpecText != "中杯 · 正常冰" || detail.Items[0].UnitPriceCents != 2400 ||
			detail.Items[0].Qty != 1 || detail.Items[0].LineAmountCents != 2400 {
			t.Fatalf("unexpected detail items: %+v", detail.Items)
		}

		status, env = requestJSON(t, http.MethodGet, merchantOrderPath(pickupA1.ID), tokenA, nil)
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("pickup detail failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		pickupDetail := decodeMerchantOrder(t, env)
		if pickupDetail.Note != "少糖" || pickupDetail.PickupCode != pickupA1.PickupCode ||
			pickupDetail.AddressDetail != "" || pickupDetail.Items[0].SpecText != "中杯 · 热" {
			t.Fatalf("unexpected pickup detail: %+v", pickupDetail)
		}

		// 租户隔离：B 不能查看或操作 A 的订单
		if status, env := requestJSON(t, http.MethodGet, merchantOrderPath(pickupA1.ID), tokenB, nil); status != http.StatusNotFound || env.Code != 40400 {
			t.Fatalf("cross-tenant detail want 404/40400, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := merchantOrderAction(t, tokenB, pickupA1.ID, "accept"); status != http.StatusNotFound || env.Code != 40400 {
			t.Fatalf("cross-tenant action want 404/40400, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := requestJSON(t, http.MethodGet, merchantOrderPath(999999), tokenA, nil); status != http.StatusNotFound || env.Code != 40400 {
			t.Fatalf("unknown order want 404/40400, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := requestJSON(t, http.MethodGet, "/api/merchant/v1/orders/abc", tokenA, nil); status != http.StatusBadRequest || env.Code != 40000 {
			t.Fatalf("invalid order id want 400/40000, got %d/%d (%s)", status, env.Code, env.Message)
		}
	})
}

func TestMerchantOrderStateTransitions(t *testing.T) {
	resetData(t)
	adminToken := loginPlatformAdmin(t)

	merchant, token, latte, americano := setupMerchantWithProducts(t, adminToken, "transitions_owner", "拾光咖啡", "静安寺店", 400)
	latteOpts := optionIDMap(t, latte.ID)
	americanoOpts := optionIDMap(t, americano.ID)

	customerToken, customerID := loginTestCustomer(t, uniquePhone())
	status, env := createAddress(t, customerToken, "林屿", "13800001111", "愚园路 168 号 1 层", true)
	if status != http.StatusCreated || env.Code != 0 {
		t.Fatalf("create address failed: %d/%d (%s)", status, env.Code, env.Message)
	}
	address1 := decodeAddress(t, env)

	newPickupOrder := func(t *testing.T) merchantOrderData {
		return createTestPickupOrder(t, customerToken, merchant.StoreID, latte,
			[]uint64{latteOpts["中杯"], latteOpts["热"]}, "")
	}
	newDeliveryOrder := func(t *testing.T) merchantOrderData {
		return createTestDeliveryOrder(t, customerToken, merchant.StoreID, americano,
			[]uint64{americanoOpts["中杯"], americanoOpts["正常冰"]}, address1.ID, 400)
	}

	t.Run("pickup order follows pending accept preparing ready completed", func(t *testing.T) {
		order := newPickupOrder(t)

		if status, env := merchantOrderAction(t, token, order.ID, "fly"); status != http.StatusBadRequest || env.Code != 40000 {
			t.Fatalf("invalid action want 400/40000, got %d/%d (%s)", status, env.Code, env.Message)
		}
		for _, action := range []string{"ready", "start_delivery", "complete_pickup", "complete_delivery"} {
			if status, env := merchantOrderAction(t, token, order.ID, action); status != http.StatusConflict || env.Code != 40900 {
				t.Fatalf("%s on pending order want 409/40900, got %d/%d (%s)", action, status, env.Code, env.Message)
			}
		}

		status, env := merchantOrderAction(t, token, order.ID, "accept")
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("accept failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		accepted := decodeMerchantOrder(t, env)
		if accepted.Status != "preparing" || accepted.ID != order.ID || accepted.PickupCode != order.PickupCode {
			t.Fatalf("unexpected accepted order: %+v", accepted)
		}
		// 顾客端同步可见最新状态
		status, env = requestJSON(t, http.MethodGet, fmt.Sprintf("/api/customer/v1/orders/%d", order.ID), customerToken, nil)
		if status != http.StatusOK || env.Code != 0 || decodeOrder(t, env).Status != "preparing" {
			t.Fatalf("customer order should see preparing: %d/%d (%s)", status, env.Code, env.Message)
		}

		// 重复接单被拒且不产生额外日志
		if status, env := merchantOrderAction(t, token, order.ID, "accept"); status != http.StatusConflict || env.Code != 40900 {
			t.Fatalf("repeat accept want 409/40900, got %d/%d (%s)", status, env.Code, env.Message)
		}
		// 自取订单不能开始配送
		if status, env := merchantOrderAction(t, token, order.ID, "start_delivery"); status != http.StatusConflict || env.Code != 40900 {
			t.Fatalf("start_delivery on pickup want 409/40900, got %d/%d (%s)", status, env.Code, env.Message)
		}
		logs := loadOrderStatusLogs(t, order.ID)
		if len(logs) != 2 || logs[1].FromStatus != "pending_accept" || logs[1].ToStatus != "preparing" ||
			logs[1].OperatorType != "merchant" || logs[1].OperatorID != merchant.OwnerUserID || logs[1].Remark != "接单" {
			t.Fatalf("unexpected logs after accept: %+v", logs)
		}

		status, env = merchantOrderAction(t, token, order.ID, "ready")
		if status != http.StatusOK || env.Code != 0 || decodeMerchantOrder(t, env).Status != "ready" {
			t.Fatalf("ready failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		for _, action := range []string{"start_delivery", "complete_delivery", "accept", "reject"} {
			if status, env := merchantOrderAction(t, token, order.ID, action); status != http.StatusConflict || env.Code != 40900 {
				t.Fatalf("%s on ready pickup order want 409/40900, got %d/%d (%s)", action, status, env.Code, env.Message)
			}
		}

		status, env = merchantOrderAction(t, token, order.ID, "complete_pickup")
		if status != http.StatusOK || env.Code != 0 || decodeMerchantOrder(t, env).Status != "completed" {
			t.Fatalf("complete_pickup failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := merchantOrderAction(t, token, order.ID, "complete_pickup"); status != http.StatusConflict || env.Code != 40900 {
			t.Fatalf("repeat complete_pickup want 409/40900, got %d/%d (%s)", status, env.Code, env.Message)
		}

		logs = loadOrderStatusLogs(t, order.ID)
		if len(logs) != 4 {
			t.Fatalf("want 4 status logs, got %+v", logs)
		}
		if logs[0].FromStatus != "" || logs[0].ToStatus != "pending_accept" || logs[0].OperatorType != "customer" || logs[0].OperatorID != customerID {
			t.Fatalf("unexpected initial log: %+v", logs[0])
		}
		if logs[1].ToStatus != "preparing" || logs[1].Remark != "接单" ||
			logs[2].FromStatus != "preparing" || logs[2].ToStatus != "ready" || logs[2].Remark != "制作完成" ||
			logs[3].FromStatus != "ready" || logs[3].ToStatus != "completed" || logs[3].Remark != "确认取餐" {
			t.Fatalf("unexpected pickup log sequence: %+v", logs)
		}
		for _, log := range logs[1:] {
			if log.OperatorType != "merchant" || log.OperatorID != merchant.OwnerUserID {
				t.Fatalf("merchant log operator wrong: %+v", log)
			}
		}
	})

	t.Run("delivery order follows pending accept preparing delivering completed", func(t *testing.T) {
		order := newDeliveryOrder(t)

		if status, env := merchantOrderAction(t, token, order.ID, "ready"); status != http.StatusConflict || env.Code != 40900 {
			t.Fatalf("ready on pending delivery want 409/40900, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := merchantOrderAction(t, token, order.ID, "accept"); status != http.StatusOK || env.Code != 0 || decodeMerchantOrder(t, env).Status != "preparing" {
			t.Fatalf("accept delivery failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := merchantOrderAction(t, token, order.ID, "ready"); status != http.StatusConflict || env.Code != 40900 {
			t.Fatalf("ready on delivery want 409/40900, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := merchantOrderAction(t, token, order.ID, "start_delivery"); status != http.StatusOK || env.Code != 0 || decodeMerchantOrder(t, env).Status != "delivering" {
			t.Fatalf("start_delivery failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := merchantOrderAction(t, token, order.ID, "complete_pickup"); status != http.StatusConflict || env.Code != 40900 {
			t.Fatalf("complete_pickup on delivery want 409/40900, got %d/%d (%s)", status, env.Code, env.Message)
		}
		status, env = merchantOrderAction(t, token, order.ID, "complete_delivery")
		if status != http.StatusOK || env.Code != 0 || decodeMerchantOrder(t, env).Status != "completed" {
			t.Fatalf("complete_delivery failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := merchantOrderAction(t, token, order.ID, "complete_delivery"); status != http.StatusConflict || env.Code != 40900 {
			t.Fatalf("repeat complete_delivery want 409/40900, got %d/%d (%s)", status, env.Code, env.Message)
		}

		logs := loadOrderStatusLogs(t, order.ID)
		if len(logs) != 4 ||
			logs[1].ToStatus != "preparing" || logs[1].Remark != "接单" ||
			logs[2].FromStatus != "preparing" || logs[2].ToStatus != "delivering" || logs[2].Remark != "开始配送" ||
			logs[3].FromStatus != "delivering" || logs[3].ToStatus != "completed" || logs[3].Remark != "确认送达" {
			t.Fatalf("unexpected delivery log sequence: %+v", logs)
		}
	})

	t.Run("reject only allowed from pending accept", func(t *testing.T) {
		order := newPickupOrder(t)
		status, env := merchantOrderAction(t, token, order.ID, "reject")
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("reject failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		rejected := decodeMerchantOrder(t, env)
		if rejected.Status != "cancelled" {
			t.Fatalf("rejected order should be cancelled: %+v", rejected)
		}
		var cancelledBy, cancelReason string
		var cancelledAt time.Time
		if err := testDB.QueryRow(
			`SELECT cancelled_by, cancel_reason, cancelled_at FROM orders WHERE id = ?`, order.ID).
			Scan(&cancelledBy, &cancelReason, &cancelledAt); err != nil {
			t.Fatalf("query cancelled order: %v", err)
		}
		if cancelledBy != "merchant" || cancelReason == "" || cancelledAt.IsZero() {
			t.Fatalf("unexpected cancel fields: by=%s reason=%s at=%v", cancelledBy, cancelReason, cancelledAt)
		}
		logs := loadOrderStatusLogs(t, order.ID)
		if len(logs) != 2 || logs[1].FromStatus != "pending_accept" || logs[1].ToStatus != "cancelled" ||
			logs[1].OperatorType != "merchant" || logs[1].OperatorID != merchant.OwnerUserID || logs[1].Remark != "拒单" {
			t.Fatalf("unexpected reject log: %+v", logs)
		}
		for _, action := range []string{"accept", "reject", "ready", "complete_pickup"} {
			if status, env := merchantOrderAction(t, token, order.ID, action); status != http.StatusConflict || env.Code != 40900 {
				t.Fatalf("%s on cancelled order want 409/40900, got %d/%d (%s)", action, status, env.Code, env.Message)
			}
		}

		// 制作中及之后不可拒单
		accepted := newDeliveryOrder(t)
		if status, env := merchantOrderAction(t, token, accepted.ID, "accept"); status != http.StatusOK || env.Code != 0 {
			t.Fatalf("accept before reject check failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := merchantOrderAction(t, token, accepted.ID, "reject"); status != http.StatusConflict || env.Code != 40900 {
			t.Fatalf("reject on preparing want 409/40900, got %d/%d (%s)", status, env.Code, env.Message)
		}
		var currentStatus string
		if err := testDB.QueryRow(`SELECT status FROM orders WHERE id = ?`, accepted.ID).Scan(&currentStatus); err != nil {
			t.Fatalf("query accepted order status: %v", err)
		}
		if currentStatus != "preparing" || len(loadOrderStatusLogs(t, accepted.ID)) != 2 {
			t.Fatalf("preparing order should remain preparing with 2 logs, got %s", currentStatus)
		}
	})

	t.Run("status change invalidates overview cache keys", func(t *testing.T) {
		order := newPickupOrder(t)
		today := time.Now().In(testLoc).Format("20060102")
		keys := []string{
			fmt.Sprintf("stats:merchant:%d:7:%s", merchant.ID, today),
			fmt.Sprintf("stats:merchant:%d:30:%s", merchant.ID, today),
			fmt.Sprintf("stats:platform:7:%s", today),
			fmt.Sprintf("stats:platform:30:%s", today),
		}
		unrelatedKey := fmt.Sprintf("stats:merchant:%d:7:%s", merchant.ID+999, today)
		ctx := context.Background()
		for _, key := range append(keys, unrelatedKey) {
			if err := testApp.Redis.SetexCtx(ctx, key, "cached", 60); err != nil {
				t.Fatalf("seed redis key %s: %v", key, err)
			}
		}
		if status, env := merchantOrderAction(t, token, order.ID, "accept"); status != http.StatusOK || env.Code != 0 {
			t.Fatalf("accept for cache invalidation failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		for _, key := range keys {
			if val, err := testApp.Redis.Get(key); err != nil || val != "" {
				t.Fatalf("stats cache key should be deleted after status change: %s val=%q err=%v", key, val, err)
			}
		}
		if val, err := testApp.Redis.Get(unrelatedKey); err != nil || val != "cached" {
			t.Fatalf("unrelated stats key should stay: val=%q err=%v", val, err)
		}
		_, _ = testApp.Redis.Del(unrelatedKey)
	})

	t.Run("concurrent duplicate actions only apply once", func(t *testing.T) {
		order := newPickupOrder(t)
		const workers = 5
		body, err := json.Marshal(map[string]string{"action": "accept"})
		if err != nil {
			t.Fatalf("marshal action: %v", err)
		}
		type result struct {
			status int
			env    envelope
			err    error
		}
		results := make(chan result, workers)
		var wg sync.WaitGroup
		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				req, err := http.NewRequest(http.MethodPost, baseURL+fmt.Sprintf("/api/merchant/v1/orders/%d/actions", order.ID), bytes.NewReader(body))
				if err != nil {
					results <- result{err: err}
					return
				}
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("Authorization", "Bearer "+token)
				resp, err := http.DefaultClient.Do(req)
				if err != nil {
					results <- result{err: err}
					return
				}
				defer resp.Body.Close()
				var env envelope
				if err := json.NewDecoder(resp.Body).Decode(&env); err != nil {
					results <- result{status: resp.StatusCode, err: err}
					return
				}
				results <- result{status: resp.StatusCode, env: env}
			}()
		}
		wg.Wait()
		close(results)

		successes := 0
		conflicts := 0
		for res := range results {
			if res.err != nil {
				t.Fatalf("concurrent action error: %v", res.err)
			}
			switch {
			case res.status == http.StatusOK && res.env.Code == 0:
				successes++
			case res.status == http.StatusConflict && res.env.Code == 40900:
				conflicts++
			default:
				t.Fatalf("unexpected concurrent response: %d/%d (%s)", res.status, res.env.Code, res.env.Message)
			}
		}
		if successes != 1 || conflicts != workers-1 {
			t.Fatalf("want exactly 1 success and %d conflicts, got success=%d conflict=%d", workers-1, successes, conflicts)
		}
		var status string
		if err := testDB.QueryRow(`SELECT status FROM orders WHERE id = ?`, order.ID).Scan(&status); err != nil {
			t.Fatalf("query order status: %v", err)
		}
		if status != "preparing" {
			t.Fatalf("order should be preparing after concurrent accept, got %s", status)
		}
		logs := loadOrderStatusLogs(t, order.ID)
		merchantLogs := 0
		for _, log := range logs {
			if log.OperatorType == "merchant" {
				merchantLogs++
			}
		}
		if merchantLogs != 1 || len(logs) != 2 {
			t.Fatalf("concurrent accept should write exactly one merchant log, got %+v", logs)
		}
		// 确认日志文本无异常
		if !strings.Contains(order.PickupCode, "A") {
			t.Fatalf("unexpected pickup code %q", order.PickupCode)
		}
	})
}
