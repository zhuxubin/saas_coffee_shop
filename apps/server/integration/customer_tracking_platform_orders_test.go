package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"
)

type customerOrderListData struct {
	List     []orderData `json:"list"`
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

func listCustomerOrders(t *testing.T, token, query string) (int, envelope, customerOrderListData) {
	t.Helper()
	status, env := requestJSON(t, http.MethodGet, "/api/customer/v1/orders"+query, token, nil)
	var data customerOrderListData
	if status == http.StatusOK {
		if err := json.Unmarshal(env.Data, &data); err != nil {
			t.Fatalf("decode customer orders: %v\ndata=%s", err, string(env.Data))
		}
	}
	return status, env, data
}

func customerCancelPath(orderID uint64) string {
	return fmt.Sprintf("/api/customer/v1/orders/%d/cancel", orderID)
}

func rawRequestStatus(t *testing.T, method, path, token string, body any) int {
	t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal raw request body: %v", err)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, baseURL+path, reader)
	if err != nil {
		t.Fatalf("build raw request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("send raw request: %v", err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode
}

func TestCustomerOrderListAndCancel(t *testing.T) {
	resetData(t)
	adminToken := loginPlatformAdmin(t)

	merchant, tokenA, latte, americano := setupMerchantWithProducts(t, adminToken, "tracking_owner", "拾光咖啡", "静安寺店", 400)
	latteOpts := optionIDMap(t, latte.ID)
	americanoOpts := optionIDMap(t, americano.ID)

	customer1Token, customer1ID := loginTestCustomer(t, uniquePhone())
	customer2Token, _ := loginTestCustomer(t, uniquePhone())
	status, env := createAddress(t, customer1Token, "林屿", "13800001111", "愚园路 168 号 1 层", true)
	if status != http.StatusCreated || env.Code != 0 {
		t.Fatalf("create address failed: %d/%d (%s)", status, env.Code, env.Message)
	}
	address1 := decodeAddress(t, env)

	pickupOrder := createTestPickupOrder(t, customer1Token, merchant.StoreID, latte,
		[]uint64{latteOpts["中杯"], latteOpts["热"]}, "少糖")
	deliveryOrder := createTestDeliveryOrder(t, customer1Token, merchant.StoreID, americano,
		[]uint64{americanoOpts["中杯"], americanoOpts["正常冰"]}, address1.ID, 400)
	otherCustomerOrder := createTestPickupOrder(t, customer2Token, merchant.StoreID, latte,
		[]uint64{latteOpts["中杯"], latteOpts["热"]}, "其他顾客")

	t.Run("customer order list requires login and lists own orders newest first", func(t *testing.T) {
		if status, env, _ := listCustomerOrders(t, "", ""); status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("anonymous list want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env, _ := listCustomerOrders(t, tokenA, ""); status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("merchant token on customer orders want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}

		status, env, data := listCustomerOrders(t, customer1Token, "")
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("list customer orders failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		if data.Total != 2 || len(data.List) != 2 || data.Page != 1 || data.PageSize != 10 {
			t.Fatalf("want 2 orders for customer1, got %+v", data)
		}
		if data.List[0].ID != deliveryOrder.ID || data.List[1].ID != pickupOrder.ID {
			t.Fatalf("orders should be newest first: %v %v", data.List[0].ID, data.List[1].ID)
		}
		newest := data.List[0]
		if newest.OrderNo != deliveryOrder.OrderNo || newest.FulfillmentMode != "delivery" ||
			newest.Status != "pending_accept" || newest.MerchantName != "拾光咖啡" || newest.StoreName != "静安寺店" ||
			newest.AddressDetail != "愚园路 168 号 1 层" || newest.ContactName != "林屿" ||
			newest.ItemsAmountCents != 2400 || newest.DeliveryFeeCents != 400 || newest.TotalAmountCents != 2800 ||
			len(newest.Items) != 1 || newest.Items[0].ProductName != "柚香冰美式" ||
			newest.Items[0].SpecText != "中杯 · 正常冰" {
			t.Fatalf("unexpected delivery order in customer list: %+v", newest)
		}
		older := data.List[1]
		if older.ID != pickupOrder.ID || older.PickupCode != pickupOrder.PickupCode ||
			older.Note != "少糖" || older.Items[0].ProductName != "燕麦拿铁" || older.TotalAmountCents != 2800 {
			t.Fatalf("unexpected pickup order in customer list: %+v", older)
		}

		// 其他顾客只看到自己的订单
		status, env, otherData := listCustomerOrders(t, customer2Token, "")
		if status != http.StatusOK || env.Code != 0 || otherData.Total != 1 ||
			otherData.List[0].ID != otherCustomerOrder.ID {
			t.Fatalf("customer2 list unexpected: %+v", otherData)
		}
	})

	t.Run("customer order list supports pagination", func(t *testing.T) {
		status, env, page1 := listCustomerOrders(t, customer1Token, "?page=1&page_size=1")
		if status != http.StatusOK || env.Code != 0 || page1.Total != 2 || len(page1.List) != 1 ||
			page1.List[0].ID != deliveryOrder.ID || page1.Page != 1 || page1.PageSize != 1 {
			t.Fatalf("page1 unexpected: %+v", page1)
		}
		status, env, page2 := listCustomerOrders(t, customer1Token, "?page=2&page_size=1")
		if status != http.StatusOK || env.Code != 0 || page2.Total != 2 || len(page2.List) != 1 ||
			page2.List[0].ID != pickupOrder.ID {
			t.Fatalf("page2 unexpected: %+v", page2)
		}
		if status, env, page3 := listCustomerOrders(t, customer1Token, "?page=3&page_size=1"); status != http.StatusOK || env.Code != 0 || len(page3.List) != 0 {
			t.Fatalf("page3 should be empty: %+v", page3)
		}
	})

	t.Run("cancel only own pending accept orders and record logs", func(t *testing.T) {
		// 其他顾客不能取消
		if status, env := requestJSON(t, http.MethodPost, customerCancelPath(pickupOrder.ID), customer2Token, nil); status != http.StatusNotFound || env.Code != 40400 {
			t.Fatalf("cross-customer cancel want 404/40400, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := requestJSON(t, http.MethodPost, customerCancelPath(999999), customer1Token, nil); status != http.StatusNotFound || env.Code != 40400 {
			t.Fatalf("unknown order cancel want 404/40400, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := requestJSON(t, http.MethodPost, customerCancelPath(pickupOrder.ID), "", nil); status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("anonymous cancel want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}

		status, env := requestJSON(t, http.MethodPost, customerCancelPath(pickupOrder.ID), customer1Token, nil)
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("cancel own order failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		cancelled := decodeOrder(t, env)
		if cancelled.Status != "cancelled" || cancelled.ID != pickupOrder.ID {
			t.Fatalf("unexpected cancelled order response: %+v", cancelled)
		}
		var cancelledBy, cancelReason string
		var cancelledAt time.Time
		if err := testDB.QueryRow(
			`SELECT cancelled_by, cancel_reason, cancelled_at FROM orders WHERE id = ?`, pickupOrder.ID).
			Scan(&cancelledBy, &cancelReason, &cancelledAt); err != nil {
			t.Fatalf("query cancelled order: %v", err)
		}
		if cancelledBy != "customer" || cancelReason == "" || cancelledAt.IsZero() {
			t.Fatalf("unexpected cancel fields: by=%s reason=%s at=%v", cancelledBy, cancelReason, cancelledAt)
		}
		logs := loadOrderStatusLogs(t, pickupOrder.ID)
		if len(logs) != 2 || logs[1].FromStatus != "pending_accept" || logs[1].ToStatus != "cancelled" ||
			logs[1].OperatorType != "customer" || logs[1].OperatorID != customer1ID || logs[1].Remark != "顾客取消" {
			t.Fatalf("unexpected cancel status log: %+v", logs)
		}
		// 重复取消被拒且不追加日志
		if status, env := requestJSON(t, http.MethodPost, customerCancelPath(pickupOrder.ID), customer1Token, nil); status != http.StatusConflict || env.Code != 40900 {
			t.Fatalf("repeat cancel want 409/40900, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if len(loadOrderStatusLogs(t, pickupOrder.ID)) != 2 {
			t.Fatalf("repeat cancel should not append status log")
		}

		// 商家端、平台端与顾客端均可见已取消状态
		status, env = requestJSON(t, http.MethodGet, merchantOrderPath(pickupOrder.ID), tokenA, nil)
		if status != http.StatusOK || env.Code != 0 || decodeMerchantOrder(t, env).Status != "cancelled" {
			t.Fatalf("merchant should see cancelled order: %d/%d (%s)", status, env.Code, env.Message)
		}
		status, env = requestJSON(t, http.MethodGet, fmt.Sprintf("/api/admin/v1/orders/%d", pickupOrder.ID), adminToken, nil)
		if status != http.StatusOK || env.Code != 0 || decodeMerchantOrder(t, env).Status != "cancelled" {
			t.Fatalf("platform should see cancelled order: %d/%d (%s)", status, env.Code, env.Message)
		}
		_, _, list := listCustomerOrders(t, customer1Token, "")
		foundCancelled := false
		for _, order := range list.List {
			if order.ID == pickupOrder.ID && order.Status == "cancelled" {
				foundCancelled = true
			}
		}
		if !foundCancelled {
			t.Fatalf("customer list should show cancelled order: %+v", list.List)
		}
	})

	t.Run("cancel invalidates overview cache", func(t *testing.T) {
		today := time.Now().In(testLoc).Format("20060102")
		keys := []string{
			fmt.Sprintf("stats:merchant:%d:7:%s", merchant.ID, today),
			fmt.Sprintf("stats:merchant:%d:30:%s", merchant.ID, today),
			fmt.Sprintf("stats:platform:7:%s", today),
			fmt.Sprintf("stats:platform:30:%s", today),
		}
		ctx := context.Background()
		for _, key := range keys {
			if err := testApp.Redis.SetexCtx(ctx, key, "cached", 60); err != nil {
				t.Fatalf("seed redis key %s: %v", key, err)
			}
		}
		if status, env := requestJSON(t, http.MethodPost, customerCancelPath(deliveryOrder.ID), customer1Token, nil); status != http.StatusOK || env.Code != 0 {
			t.Fatalf("cancel delivery order failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		for _, key := range keys {
			if val, err := testApp.Redis.Get(key); err != nil || val != "" {
				t.Fatalf("stats cache key should be deleted after cancel: %s val=%q err=%v", key, val, err)
			}
		}
	})

	t.Run("merchant progress visible to customer and cancel blocked after accept", func(t *testing.T) {
		order := createTestPickupOrder(t, customer1Token, merchant.StoreID, latte,
			[]uint64{latteOpts["中杯"], latteOpts["热"]}, "")
		if status, env := merchantOrderAction(t, tokenA, order.ID, "accept"); status != http.StatusOK || env.Code != 0 {
			t.Fatalf("merchant accept failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		status, env := requestJSON(t, http.MethodGet, fmt.Sprintf("/api/customer/v1/orders/%d", order.ID), customer1Token, nil)
		if status != http.StatusOK || env.Code != 0 || decodeOrder(t, env).Status != "preparing" {
			t.Fatalf("customer should see preparing: %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := requestJSON(t, http.MethodPost, customerCancelPath(order.ID), customer1Token, nil); status != http.StatusConflict || env.Code != 40900 {
			t.Fatalf("cancel preparing order want 409/40900, got %d/%d (%s)", status, env.Code, env.Message)
		}

		if status, env := merchantOrderAction(t, tokenA, order.ID, "ready"); status != http.StatusOK || env.Code != 0 {
			t.Fatalf("merchant ready failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		status, env = requestJSON(t, http.MethodGet, fmt.Sprintf("/api/customer/v1/orders/%d", order.ID), customer1Token, nil)
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("get order after ready failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		ready := decodeOrder(t, env)
		if ready.Status != "ready" || ready.PickupCode != order.PickupCode || len(ready.Items) != 1 {
			t.Fatalf("customer should see ready order with pickup code: %+v", ready)
		}
		if status, env := requestJSON(t, http.MethodPost, customerCancelPath(order.ID), customer1Token, nil); status != http.StatusConflict || env.Code != 40900 {
			t.Fatalf("cancel ready order want 409/40900, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := merchantOrderAction(t, tokenA, order.ID, "complete_pickup"); status != http.StatusOK || env.Code != 0 {
			t.Fatalf("merchant complete_pickup failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		status, env = requestJSON(t, http.MethodGet, fmt.Sprintf("/api/customer/v1/orders/%d", order.ID), customer1Token, nil)
		if status != http.StatusOK || env.Code != 0 || decodeOrder(t, env).Status != "completed" {
			t.Fatalf("customer should see completed: %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := requestJSON(t, http.MethodPost, customerCancelPath(order.ID), customer1Token, nil); status != http.StatusConflict || env.Code != 40900 {
			t.Fatalf("cancel completed order want 409/40900, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if len(loadOrderStatusLogs(t, order.ID)) != 4 {
			t.Fatalf("merchant transitions should produce 4 status logs")
		}
	})
}

func TestPlatformOrderListAndDetailReadOnly(t *testing.T) {
	resetData(t)
	adminToken := loginPlatformAdmin(t)

	merchantA, tokenA, latteA, americanoA := setupMerchantWithProducts(t, adminToken, "platform_owner_a", "拾光咖啡", "静安寺店", 400)
	latteOpts := optionIDMap(t, latteA.ID)
	americanoOpts := optionIDMap(t, americanoA.ID)

	// 商家 B 单独创建不同名称商品用于商品搜索区分
	payloadB := sampleMerchantPayload("platform_owner_b")
	payloadB.Name, payloadB.StoreName, payloadB.StoreAddress = "山野制所", "愚园路店", "愚园路 518 号"
	payloadB.OpenTime, payloadB.CloseTime = "00:00", "23:59"
	payloadB.DeliveryFeeCents = 500
	merchantB := createApprovedMerchant(t, adminToken, payloadB)
	tokenB := loginMerchant(t, "platform_owner_b", "secret123")
	_, _, catsB := listCategories(t, tokenB)
	status, env := requestJSON(t, http.MethodPost, "/api/merchant/v1/products", tokenB,
		productPayload("抹茶拿铁", "宇治抹茶 · 鲜奶", catsB.List[0].ID, 3000, "hot"))
	if status != http.StatusCreated || env.Code != 0 {
		t.Fatalf("create matcha failed: %d/%d (%s)", status, env.Code, env.Message)
	}
	matchaB := decodeProduct(t, env)
	matchaOpts := optionIDMap(t, matchaB.ID)

	customerToken, customerID := loginTestCustomer(t, uniquePhone())
	if _, err := testDB.Exec(`UPDATE customers SET name = ? WHERE id = ?`, "林屿", customerID); err != nil {
		t.Fatalf("set customer name: %v", err)
	}
	status, env = createAddress(t, customerToken, "林屿", "13800001111", "愚园路 168 号 1 层", true)
	if status != http.StatusCreated || env.Code != 0 {
		t.Fatalf("create address failed: %d/%d (%s)", status, env.Code, env.Message)
	}
	address1 := decodeAddress(t, env)

	pickupA := createTestPickupOrder(t, customerToken, merchantA.StoreID, latteA,
		[]uint64{latteOpts["中杯"], latteOpts["热"]}, "少糖")
	deliveryA := createTestDeliveryOrder(t, customerToken, merchantA.StoreID, americanoA,
		[]uint64{americanoOpts["中杯"], americanoOpts["正常冰"]}, address1.ID, 400)
	pickupB := createTestPickupOrder(t, customerToken, merchantB.StoreID, matchaB,
		[]uint64{matchaOpts["中杯"], matchaOpts["热"]}, "")

	// 将商家 A 的拿铁订单推进至制作中，用于状态筛选
	if status, env := merchantOrderAction(t, tokenA, pickupA.ID, "accept"); status != http.StatusOK || env.Code != 0 {
		t.Fatalf("accept pickupA failed: %d/%d (%s)", status, env.Code, env.Message)
	}

	t.Run("admin order endpoints require platform admin token", func(t *testing.T) {
		if status, env, _ := listPlatformOrders(t, ""); status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("anonymous list want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env, _ := listPlatformOrders(t, tokenA); status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("merchant token want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env, _ := listPlatformOrders(t, customerToken); status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("customer token want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := requestJSON(t, http.MethodGet, fmt.Sprintf("/api/admin/v1/orders/%d", pickupA.ID), tokenA, nil); status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("merchant token detail want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}
	})

	t.Run("admin list returns cross merchant orders with filters", func(t *testing.T) {
		status, env, data := listPlatformOrders(t, adminToken)
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("platform list failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		if data.Total != 3 || len(data.List) != 3 {
			t.Fatalf("want 3 platform orders, got total=%d len=%d", data.Total, len(data.List))
		}
		if data.List[0].ID != pickupB.ID || data.List[1].ID != deliveryA.ID || data.List[2].ID != pickupA.ID {
			t.Fatalf("platform orders should be newest first: %v %v %v", data.List[0].ID, data.List[1].ID, data.List[2].ID)
		}
		newest := data.List[0]
		if newest.MerchantID != merchantB.ID || newest.MerchantName != "山野制所" || newest.StoreName != "愚园路店" ||
			newest.Status != "pending_accept" || newest.Items[0].ProductName != "抹茶拿铁" ||
			newest.TotalAmountCents != 3000 {
			t.Fatalf("unexpected platform order row: %+v", newest)
		}
		accepted := data.List[2]
		if accepted.ID != pickupA.ID || accepted.Status != "preparing" || accepted.MerchantName != "拾光咖啡" ||
			accepted.Note != "少糖" || accepted.PickupCode == "" {
			t.Fatalf("unexpected accepted platform order row: %+v", accepted)
		}
		delivery := data.List[1]
		if delivery.ID != deliveryA.ID || delivery.FulfillmentMode != "delivery" ||
			delivery.DeliveryFeeCents != 400 || delivery.TotalAmountCents != 2800 ||
			delivery.AddressDetail != "愚园路 168 号 1 层" {
			t.Fatalf("unexpected delivery platform order row: %+v", delivery)
		}

		// 状态筛选
		_, _, pending := mustListPlatformOrders(t, adminToken, "?status=pending_accept")
		if pending.Total != 2 || len(pending.List) != 2 {
			t.Fatalf("pending filter unexpected: %+v", pending)
		}
		for _, order := range pending.List {
			if order.Status != "pending_accept" {
				t.Fatalf("status filter leaked order: %+v", order)
			}
		}
		_, _, preparing := mustListPlatformOrders(t, adminToken, "?status=preparing")
		if preparing.Total != 1 || preparing.List[0].ID != pickupA.ID {
			t.Fatalf("preparing filter unexpected: %+v", preparing)
		}
		_, _, cancelled := mustListPlatformOrders(t, adminToken, "?status=cancelled")
		if cancelled.Total != 0 || len(cancelled.List) != 0 {
			t.Fatalf("cancelled filter should be empty: %+v", cancelled)
		}
		if status, env := requestJSON(t, http.MethodGet, "/api/admin/v1/orders?status=bad", adminToken, nil); status != http.StatusBadRequest || env.Code != 40000 {
			t.Fatalf("invalid status filter want 400/40000, got %d/%d (%s)", status, env.Code, env.Message)
		}

		// 商家筛选
		_, _, onlyA := mustListPlatformOrders(t, adminToken, fmt.Sprintf("?merchant_id=%d", merchantA.ID))
		if onlyA.Total != 2 || len(onlyA.List) != 2 {
			t.Fatalf("merchant A filter unexpected: %+v", onlyA)
		}
		for _, order := range onlyA.List {
			if order.MerchantID != merchantA.ID {
				t.Fatalf("merchant filter leaked order: %+v", order)
			}
		}
		_, _, onlyB := mustListPlatformOrders(t, adminToken, fmt.Sprintf("?merchant_id=%d", merchantB.ID))
		if onlyB.Total != 1 || onlyB.List[0].ID != pickupB.ID {
			t.Fatalf("merchant B filter unexpected: %+v", onlyB)
		}
		_, _, none := mustListPlatformOrders(t, adminToken, "?merchant_id=999999")
		if none.Total != 0 || len(none.List) != 0 {
			t.Fatalf("unknown merchant filter should be empty: %+v", none)
		}
		for _, query := range []string{"?merchant_id=abc", "?merchant_id=0"} {
			if status, env := requestJSON(t, http.MethodGet, "/api/admin/v1/orders"+query, adminToken, nil); status != http.StatusBadRequest || env.Code != 40000 {
				t.Fatalf("%s want 400/40000, got %d/%d (%s)", query, status, env.Code, env.Message)
			}
		}
	})

	t.Run("admin search by merchant order no and product", func(t *testing.T) {
		_, _, byNo := mustListPlatformOrders(t, adminToken, "?keyword="+pickupB.OrderNo)
		if byNo.Total != 1 || byNo.List[0].ID != pickupB.ID {
			t.Fatalf("order no search unexpected: %+v", byNo)
		}
		_, _, byMatcha := mustListPlatformOrders(t, adminToken, "?keyword=抹茶")
		if byMatcha.Total != 1 || byMatcha.List[0].ID != pickupB.ID {
			t.Fatalf("product search matcha unexpected: %+v", byMatcha)
		}
		_, _, byLatte := mustListPlatformOrders(t, adminToken, "?keyword=燕麦")
		if byLatte.Total != 1 || byLatte.List[0].ID != pickupA.ID {
			t.Fatalf("product search latte unexpected: %+v", byLatte)
		}
		_, _, byMerchant := mustListPlatformOrders(t, adminToken, "?keyword=山野")
		if byMerchant.Total != 1 || byMerchant.List[0].ID != pickupB.ID {
			t.Fatalf("merchant search unexpected: %+v", byMerchant)
		}
		_, _, byMerchantA := mustListPlatformOrders(t, adminToken, "?keyword=拾光")
		if byMerchantA.Total != 2 || len(byMerchantA.List) != 2 {
			t.Fatalf("merchant A name search unexpected: %+v", byMerchantA)
		}
		_, _, combined := mustListPlatformOrders(t, adminToken,
			fmt.Sprintf("?status=pending_accept&merchant_id=%d&keyword=拾光", merchantA.ID))
		if combined.Total != 1 || combined.List[0].ID != deliveryA.ID {
			t.Fatalf("combined search unexpected: %+v", combined)
		}
		_, _, missing := mustListPlatformOrders(t, adminToken, "?keyword=不存在的关键字")
		if missing.Total != 0 || len(missing.List) != 0 {
			t.Fatalf("missing keyword should be empty: %+v", missing)
		}
	})

	t.Run("admin list pagination", func(t *testing.T) {
		_, _, page1 := mustListPlatformOrders(t, adminToken, "?page=1&page_size=2")
		if page1.Total != 3 || len(page1.List) != 2 || page1.Page != 1 || page1.PageSize != 2 {
			t.Fatalf("page1 unexpected: %+v", page1)
		}
		_, _, page2 := mustListPlatformOrders(t, adminToken, "?page=2&page_size=2")
		if page2.Total != 3 || len(page2.List) != 1 {
			t.Fatalf("page2 unexpected: %+v", page2)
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
		_, _, page3 := mustListPlatformOrders(t, adminToken, "?page=3&page_size=2")
		if len(page3.List) != 0 {
			t.Fatalf("page3 should be empty: %+v", page3)
		}
	})

	t.Run("admin detail is readable for any merchant order", func(t *testing.T) {
		status, env := requestJSON(t, http.MethodGet, fmt.Sprintf("/api/admin/v1/orders/%d", pickupA.ID), adminToken, nil)
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("admin detail failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		detail := decodeMerchantOrder(t, env)
		if detail.ID != pickupA.ID || detail.Status != "preparing" || detail.MerchantName != "拾光咖啡" ||
			detail.StoreName != "静安寺店" || detail.CustomerName != "林屿" ||
			detail.CustomerPhone == "" || detail.PickupCode != pickupA.PickupCode ||
			detail.Note != "少糖" || detail.ItemsAmountCents != 2800 || detail.TotalAmountCents != 2800 ||
			len(detail.Items) != 1 || detail.Items[0].SpecText != "中杯 · 热" {
			t.Fatalf("unexpected admin detail: %+v", detail)
		}

		status, env = requestJSON(t, http.MethodGet, fmt.Sprintf("/api/admin/v1/orders/%d", deliveryA.ID), adminToken, nil)
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("admin delivery detail failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		deliveryDetail := decodeMerchantOrder(t, env)
		if deliveryDetail.FulfillmentMode != "delivery" || deliveryDetail.AddressDetail != "愚园路 168 号 1 层" ||
			deliveryDetail.ContactName != "林屿" || deliveryDetail.ContactPhone != "13800001111" ||
			deliveryDetail.DeliveryFeeCents != 400 || deliveryDetail.TotalAmountCents != 2800 {
			t.Fatalf("unexpected admin delivery detail: %+v", deliveryDetail)
		}

		if status, env := requestJSON(t, http.MethodGet, "/api/admin/v1/orders/999999", adminToken, nil); status != http.StatusNotFound || env.Code != 40400 {
			t.Fatalf("unknown admin order want 404/40400, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := requestJSON(t, http.MethodGet, "/api/admin/v1/orders/abc", adminToken, nil); status != http.StatusBadRequest || env.Code != 40000 {
			t.Fatalf("invalid admin order id want 400/40000, got %d/%d (%s)", status, env.Code, env.Message)
		}
	})

	t.Run("platform admin cannot advance order status", func(t *testing.T) {
		beforeLogs := len(loadOrderStatusLogs(t, pickupB.ID))
		// 平台路径未注册推进接口
		if status := rawRequestStatus(t, http.MethodPost, fmt.Sprintf("/api/admin/v1/orders/%d/actions", pickupB.ID),
			adminToken, map[string]string{"action": "accept"}); status != http.StatusNotFound {
			t.Fatalf("admin order action route should not exist, got status %d", status)
		}
		// 平台 token 直接调用商家推进接口被拒绝
		if status, env := merchantOrderAction(t, adminToken, pickupB.ID, "accept"); status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("admin token on merchant action want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}
		var statusValue string
		if err := testDB.QueryRow(`SELECT status FROM orders WHERE id = ?`, pickupB.ID).Scan(&statusValue); err != nil {
			t.Fatalf("query pickupB status: %v", err)
		}
		if statusValue != "pending_accept" {
			t.Fatalf("order status should stay pending_accept, got %s", statusValue)
		}
		if afterLogs := len(loadOrderStatusLogs(t, pickupB.ID)); afterLogs != beforeLogs {
			t.Fatalf("rejected advance attempts should not write logs: before=%d after=%d", beforeLogs, afterLogs)
		}
	})
}

func listPlatformOrders(t *testing.T, token string) (int, envelope, merchantOrderListData) {
	t.Helper()
	return listPlatformOrdersWithQuery(t, token, "")
}

func listPlatformOrdersWithQuery(t *testing.T, token, query string) (int, envelope, merchantOrderListData) {
	t.Helper()
	status, env := requestJSON(t, http.MethodGet, "/api/admin/v1/orders"+query, token, nil)
	var data merchantOrderListData
	if status == http.StatusOK {
		if err := json.Unmarshal(env.Data, &data); err != nil {
			t.Fatalf("decode platform orders: %v\ndata=%s", err, string(env.Data))
		}
	}
	return status, env, data
}

func mustListPlatformOrders(t *testing.T, token, query string) (int, envelope, merchantOrderListData) {
	t.Helper()
	status, env, data := listPlatformOrdersWithQuery(t, token, query)
	if status != http.StatusOK || env.Code != 0 {
		t.Fatalf("list platform orders %s failed: %d/%d (%s)", query, status, env.Code, env.Message)
	}
	return status, env, data
}
