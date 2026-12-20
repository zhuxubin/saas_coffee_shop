package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"
)

type analyticsTrendPoint struct {
	Date        string `json:"date"`
	AmountCents int64  `json:"amount_cents"`
}

type analyticsTopProduct struct {
	ProductID uint64 `json:"product_id"`
	Name      string `json:"name"`
	ImageURL  string `json:"image_url"`
	SoldQty   int64  `json:"sold_qty"`
}

type analyticsRankingItem struct {
	MerchantID   uint64 `json:"merchant_id"`
	MerchantName string `json:"merchant_name"`
	AmountCents  int64  `json:"amount_cents"`
	OrderCount   int64  `json:"order_count"`
}

type analyticsLatestOrder struct {
	ID               uint64 `json:"id"`
	OrderNo          string `json:"order_no"`
	Status           string `json:"status"`
	FulfillmentMode  string `json:"fulfillment_mode"`
	TimeMode         string `json:"time_mode"`
	ExpectedStartAt  string `json:"expected_start_at"`
	ExpectedEndAt    string `json:"expected_end_at"`
	CreatedAt        string `json:"created_at"`
	TotalAmountCents int64  `json:"total_amount_cents"`
	MerchantID       uint64 `json:"merchant_id"`
	MerchantName     string `json:"merchant_name"`
	StoreName        string `json:"store_name"`
	FirstProductName string `json:"first_product_name"`
	TotalQty         int64  `json:"total_qty"`
	ItemCount        int64  `json:"item_count"`
}

type merchantOverviewData struct {
	Period                  int                    `json:"period"`
	StartDate               string                 `json:"start_date"`
	EndDate                 string                 `json:"end_date"`
	RevenueCents            int64                  `json:"revenue_cents"`
	RevenueChangePercent    float64                `json:"revenue_change_percent"`
	OrderCount              int64                  `json:"order_count"`
	OrderCountChangePercent float64                `json:"order_count_change_percent"`
	PendingCount            int64                  `json:"pending_count"`
	OnSaleCount             int64                  `json:"on_sale_count"`
	Trend                   []analyticsTrendPoint  `json:"trend"`
	TopProducts             []analyticsTopProduct  `json:"top_products"`
	LatestOrders            []analyticsLatestOrder `json:"latest_orders"`
}

type platformOverviewData struct {
	Period                   int                    `json:"period"`
	StartDate                string                 `json:"start_date"`
	EndDate                  string                 `json:"end_date"`
	TotalAmountCents         int64                  `json:"total_amount_cents"`
	TotalAmountChangePercent float64                `json:"total_amount_change_percent"`
	OrderCount               int64                  `json:"order_count"`
	OrderCountChangePercent  float64                `json:"order_count_change_percent"`
	ActiveMerchantCount      int64                  `json:"active_merchant_count"`
	PendingMerchantCount     int64                  `json:"pending_merchant_count"`
	Trend                    []analyticsTrendPoint  `json:"trend"`
	MerchantRanking          []analyticsRankingItem `json:"merchant_ranking"`
	LatestOrders             []analyticsLatestOrder `json:"latest_orders"`
}

func fetchMerchantOverview(t *testing.T, token, query string) (int, envelope, merchantOverviewData) {
	t.Helper()
	status, env := requestJSON(t, http.MethodGet, "/api/merchant/v1/overview"+query, token, nil)
	var data merchantOverviewData
	if status == http.StatusOK {
		if err := json.Unmarshal(env.Data, &data); err != nil {
			t.Fatalf("decode merchant overview: %v\ndata=%s", err, string(env.Data))
		}
	}
	return status, env, data
}

func fetchPlatformOverview(t *testing.T, token, query string) (int, envelope, platformOverviewData) {
	t.Helper()
	status, env := requestJSON(t, http.MethodGet, "/api/admin/v1/overview"+query, token, nil)
	var data platformOverviewData
	if status == http.StatusOK {
		if err := json.Unmarshal(env.Data, &data); err != nil {
			t.Fatalf("decode platform overview: %v\ndata=%s", err, string(env.Data))
		}
	}
	return status, env, data
}

func analyticsDayAt(base time.Time, offset, hour int) time.Time {
	return time.Date(base.Year(), base.Month(), base.Day(), hour, 0, 0, 0, testLoc).AddDate(0, 0, offset)
}

func clearStatsCache(t *testing.T) {
	t.Helper()
	if _, err := testApp.Redis.Do("FLUSHDB"); err != nil {
		t.Fatalf("flush test redis: %v", err)
	}
}

func setOrderFixture(t *testing.T, orderID uint64, createdAt time.Time, status string) {
	t.Helper()
	if _, err := testDB.Exec(`UPDATE orders SET created_at = ?, status = ? WHERE id = ?`,
		createdAt, status, orderID); err != nil {
		t.Fatalf("update order fixture: %v", err)
	}
}

func createPickupOrderQty(t *testing.T, token string, storeID uint64, product productItem, optionIDs []uint64, qty int, note string) orderData {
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
		"expected_total_amount_cents": product.BasePriceCents * int64(qty),
		"items": []map[string]any{
			{"product_id": product.ID, "spec_option_ids": optionIDs, "qty": qty},
		},
	})
	if status != http.StatusCreated || env.Code != 0 {
		t.Fatalf("create pickup order qty=%d failed: %d/%d (%s)", qty, status, env.Code, env.Message)
	}
	return decodeOrder(t, env)
}

func trendMap(points []analyticsTrendPoint) map[string]int64 {
	result := make(map[string]int64, len(points))
	for _, point := range points {
		result[point.Date] = point.AmountCents
	}
	return result
}

func TestMerchantOverviewMetricsAndPeriods(t *testing.T) {
	resetData(t)
	clearStatsCache(t)
	adminToken := loginPlatformAdmin(t)

	merchantA, tokenA, latte, americano := setupMerchantWithProducts(t, adminToken, "analytics_owner_a", "拾光咖啡", "静安寺店", 400)
	latteOpts := optionIDMap(t, latte.ID)
	americanoOpts := optionIDMap(t, americano.ID)

	customerToken, _ := loginTestCustomer(t, uniquePhone())
	status, env := createAddress(t, customerToken, "林屿", "13800001111", "愚园路 168 号 1 层", true)
	if status != http.StatusCreated || env.Code != 0 {
		t.Fatalf("create address failed: %d/%d (%s)", status, env.Code, env.Message)
	}
	address1 := decodeAddress(t, env)

	today := time.Now().In(testLoc)
	// 素材订单：当前 7 天 3 笔有效（2800+2800+5600），上期 7 天 1 笔 2800，取消单 1 笔不计入
	p1 := createPickupOrderQty(t, customerToken, merchantA.StoreID, latte,
		[]uint64{latteOpts["中杯"], latteOpts["热"]}, 1, "第一单")
	p2 := createTestDeliveryOrder(t, customerToken, merchantA.StoreID, americano,
		[]uint64{americanoOpts["中杯"], americanoOpts["正常冰"]}, address1.ID, 400)
	p3 := createPickupOrderQty(t, customerToken, merchantA.StoreID, latte,
		[]uint64{latteOpts["中杯"], latteOpts["热"]}, 2, "双杯单")
	cancelled := createTestPickupOrder(t, customerToken, merchantA.StoreID, latte,
		[]uint64{latteOpts["中杯"], latteOpts["热"]}, "取消单")
	old := createTestPickupOrder(t, customerToken, merchantA.StoreID, latte,
		[]uint64{latteOpts["中杯"], latteOpts["热"]}, "上期旧单")

	setOrderFixture(t, p1.ID, analyticsDayAt(today, 0, 9), "completed")
	setOrderFixture(t, p2.ID, analyticsDayAt(today, -2, 9), "pending_accept")
	setOrderFixture(t, p3.ID, analyticsDayAt(today, -5, 9), "completed")
	setOrderFixture(t, cancelled.ID, analyticsDayAt(today, -1, 9), "cancelled")
	setOrderFixture(t, old.ID, analyticsDayAt(today, -10, 9), "completed")

	t.Run("merchant overview requires merchant token and validates period", func(t *testing.T) {
		if status, env, _ := fetchMerchantOverview(t, "", "?period=7"); status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("anonymous overview want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env, _ := fetchMerchantOverview(t, adminToken, "?period=7"); status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("admin token on merchant overview want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env, _ := fetchMerchantOverview(t, customerToken, "?period=7"); status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("customer token on merchant overview want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}
		for _, query := range []string{"?period=14", "?period=abc"} {
			if status, env, _ := fetchMerchantOverview(t, tokenA, query); status != http.StatusBadRequest || env.Code != 40000 {
				t.Fatalf("%s want 400/40000, got %d/%d (%s)", query, status, env.Code, env.Message)
			}
		}
		// 默认 period=7
		status, env, data := fetchMerchantOverview(t, tokenA, "")
		if status != http.StatusOK || env.Code != 0 || data.Period != 7 {
			t.Fatalf("default period should be 7: %d/%d %+v", status, env.Code, data)
		}
	})

	t.Run("last 7 days metrics trend ranking and latest orders", func(t *testing.T) {
		status, env, data := fetchMerchantOverview(t, tokenA, "?period=7")
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("merchant overview 7d failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		start := analyticsDayAt(today, -6, 0).Format("2006-01-02")
		end := today.Format("2006-01-02")
		if data.Period != 7 || data.StartDate != start || data.EndDate != end {
			t.Fatalf("unexpected range: %+v", data)
		}
		if data.RevenueCents != 11200 || data.OrderCount != 3 {
			t.Fatalf("want revenue=11200 orders=3, got revenue=%d orders=%d", data.RevenueCents, data.OrderCount)
		}
		if data.RevenueChangePercent != 300 || data.OrderCountChangePercent != 200 {
			t.Fatalf("want change 300/200, got %v/%v", data.RevenueChangePercent, data.OrderCountChangePercent)
		}
		if data.PendingCount != 1 || data.OnSaleCount != 2 {
			t.Fatalf("want pending=1 on_sale=2, got pending=%d on_sale=%d", data.PendingCount, data.OnSaleCount)
		}

		if len(data.Trend) != 7 {
			t.Fatalf("trend should have 7 points, got %d", len(data.Trend))
		}
		metric := trendMap(data.Trend)
		wantTrend := map[string]int64{
			analyticsDayAt(today, -6, 0).Format("2006-01-02"): 0,
			analyticsDayAt(today, -5, 0).Format("2006-01-02"): 5600,
			analyticsDayAt(today, -4, 0).Format("2006-01-02"): 0,
			analyticsDayAt(today, -3, 0).Format("2006-01-02"): 0,
			analyticsDayAt(today, -2, 0).Format("2006-01-02"): 2800,
			analyticsDayAt(today, -1, 0).Format("2006-01-02"): 0,
			analyticsDayAt(today, 0, 0).Format("2006-01-02"):  2800,
		}
		for date, want := range wantTrend {
			if metric[date] != want {
				t.Fatalf("trend %s want %d, got %d (all=%v)", date, want, metric[date], metric)
			}
		}
		if data.Trend[0].Date != start || data.Trend[len(data.Trend)-1].Date != end {
			t.Fatalf("trend dates order unexpected: first=%s last=%s", data.Trend[0].Date, data.Trend[len(data.Trend)-1].Date)
		}

		if len(data.TopProducts) != 2 ||
			data.TopProducts[0].ProductID != latte.ID || data.TopProducts[0].Name != "燕麦拿铁" ||
			data.TopProducts[0].SoldQty != 3 ||
			data.TopProducts[1].ProductID != americano.ID || data.TopProducts[1].SoldQty != 1 {
			t.Fatalf("unexpected top products: %+v", data.TopProducts)
		}

		if len(data.LatestOrders) != 3 {
			t.Fatalf("want 3 latest orders, got %d", len(data.LatestOrders))
		}
		latest0 := data.LatestOrders[0]
		if latest0.ID != p1.ID || latest0.OrderNo != p1.OrderNo || latest0.Status != "completed" ||
			latest0.MerchantName != "拾光咖啡" || latest0.StoreName != "静安寺店" ||
			latest0.FirstProductName != "燕麦拿铁" || latest0.TotalQty != 1 || latest0.ItemCount != 1 ||
			latest0.TotalAmountCents != 2800 || latest0.CreatedAt == "" {
			t.Fatalf("unexpected latest order[0]: %+v", latest0)
		}
		if data.LatestOrders[1].ID != cancelled.ID || data.LatestOrders[1].Status != "cancelled" {
			t.Fatalf("latest orders should include cancelled order: %+v", data.LatestOrders[1])
		}
		if data.LatestOrders[2].ID != p2.ID || data.LatestOrders[2].Status != "pending_accept" ||
			data.LatestOrders[2].FulfillmentMode != "delivery" || data.LatestOrders[2].TotalAmountCents != 2800 {
			t.Fatalf("unexpected latest order[2]: %+v", data.LatestOrders[2])
		}
	})

	t.Run("last 30 days includes prior 7 day orders and handles zero previous period", func(t *testing.T) {
		status, env, data := fetchMerchantOverview(t, tokenA, "?period=30")
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("merchant overview 30d failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		start := analyticsDayAt(today, -29, 0).Format("2006-01-02")
		if data.Period != 30 || data.StartDate != start || data.EndDate != today.Format("2006-01-02") {
			t.Fatalf("unexpected 30d range: %+v", data)
		}
		if data.RevenueCents != 14000 || data.OrderCount != 4 {
			t.Fatalf("want 30d revenue=14000 orders=4, got %d/%d", data.RevenueCents, data.OrderCount)
		}
		if data.RevenueChangePercent != 0 || data.OrderCountChangePercent != 0 {
			t.Fatalf("zero previous period should yield 0%% change, got %v/%v",
				data.RevenueChangePercent, data.OrderCountChangePercent)
		}
		if len(data.Trend) != 30 {
			t.Fatalf("30d trend should have 30 points, got %d", len(data.Trend))
		}
		var trendSum int64
		for _, point := range data.Trend {
			trendSum += point.AmountCents
		}
		if trendSum != 14000 {
			t.Fatalf("30d trend sum should be 14000, got %d", trendSum)
		}
		metric := trendMap(data.Trend)
		if metric[analyticsDayAt(today, -10, 0).Format("2006-01-02")] != 2800 {
			t.Fatalf("30d trend should include old order: %v", metric)
		}
		if len(data.TopProducts) != 2 || data.TopProducts[0].ProductID != latte.ID || data.TopProducts[0].SoldQty != 4 {
			t.Fatalf("30d top products should accumulate latte qty=4: %+v", data.TopProducts)
		}
	})

	t.Run("merchant overview is scoped to own merchant", func(t *testing.T) {
		// 商家 B 的订单不应影响商家 A 的概览
		merchantB, _, latteB, _ := setupMerchantWithProducts(t, adminToken, "analytics_owner_b_iso", "山野制所", "愚园路店", 500)
		latteBOpts := optionIDMap(t, latteB.ID)
		// 先缓存 A 的概览
		_, _, before := fetchMerchantOverview(t, tokenA, "?period=7")
		orderB := createPickupOrderQty(t, customerToken, merchantB.StoreID, latteB,
			[]uint64{latteBOpts["中杯"], latteBOpts["热"]}, 1, "")
		setOrderFixture(t, orderB.ID, analyticsDayAt(today, 0, 10), "completed")
		_, _, after := fetchMerchantOverview(t, tokenA, "?period=7")
		if after.RevenueCents != before.RevenueCents || after.RevenueCents != 11200 ||
			after.OrderCount != 3 || len(after.TopProducts) != 2 || after.TopProducts[0].ProductID != latte.ID {
			t.Fatalf("merchant A overview should exclude merchant B: before=%+v after=%+v", before, after)
		}
		for _, order := range after.LatestOrders {
			if order.MerchantID != merchantA.ID {
				t.Fatalf("merchant A latest orders leaked merchant B: %+v", order)
			}
		}
	})
}

func TestPlatformOverviewMetrics(t *testing.T) {
	resetData(t)
	clearStatsCache(t)
	adminToken := loginPlatformAdmin(t)

	// 商家 A
	merchantA, tokenA, latteA, americanoA := setupMerchantWithProducts(t, adminToken, "analytics_platform_a", "拾光咖啡", "静安寺店", 400)
	latteOpts := optionIDMap(t, latteA.ID)
	americanoOpts := optionIDMap(t, americanoA.ID)
	customerToken, _ := loginTestCustomer(t, uniquePhone())
	status, env := createAddress(t, customerToken, "林屿", "13800001111", "愚园路 168 号 1 层", true)
	if status != http.StatusCreated || env.Code != 0 {
		t.Fatalf("create address failed: %d/%d (%s)", status, env.Code, env.Message)
	}
	address1 := decodeAddress(t, env)

	// 商家 B（两个不同商品）
	payloadB := sampleMerchantPayload("analytics_platform_b")
	payloadB.Name, payloadB.StoreName, payloadB.StoreAddress = "山野制所", "愚园路店", "愚园路 518 号"
	payloadB.OpenTime, payloadB.CloseTime = "00:00", "23:59"
	payloadB.DeliveryFeeCents = 500
	merchantB := createApprovedMerchant(t, adminToken, payloadB)
	tokenB := loginMerchant(t, "analytics_platform_b", "secret123")
	_, _, catsB := listCategories(t, tokenB)
	status, env = requestJSON(t, http.MethodPost, "/api/merchant/v1/products", tokenB,
		productPayload("抹茶拿铁", "宇治抹茶 · 鲜奶", catsB.List[0].ID, 3000, "hot"))
	if status != http.StatusCreated || env.Code != 0 {
		t.Fatalf("create matcha failed: %d/%d (%s)", status, env.Code, env.Message)
	}
	matchaB := decodeProduct(t, env)
	status, env = requestJSON(t, http.MethodPost, "/api/merchant/v1/products", tokenB,
		productPayload("可可冷萃", "可可 · 冷萃", catsB.List[1].ID, 2600, "cold"))
	if status != http.StatusCreated || env.Code != 0 {
		t.Fatalf("create cocoa failed: %d/%d (%s)", status, env.Code, env.Message)
	}
	cocoaB := decodeProduct(t, env)
	matchaOpts := optionIDMap(t, matchaB.ID)
	cocoaOpts := optionIDMap(t, cocoaB.ID)

	// 待审核商家 C：只影响平台待审核商家数
	testDB.Exec(`DELETE FROM admin_users WHERE username = 'analytics_platform_c'`)
	createMerchant(t, adminToken, sampleMerchantPayload("analytics_platform_c"))

	today := time.Now().In(testLoc)

	p1 := createPickupOrderQty(t, customerToken, merchantA.StoreID, latteA,
		[]uint64{latteOpts["中杯"], latteOpts["热"]}, 1, "")
	p2 := createTestDeliveryOrder(t, customerToken, merchantA.StoreID, americanoA,
		[]uint64{americanoOpts["中杯"], americanoOpts["正常冰"]}, address1.ID, 400)
	p3 := createPickupOrderQty(t, customerToken, merchantA.StoreID, latteA,
		[]uint64{latteOpts["中杯"], latteOpts["热"]}, 2, "")
	cancelled := createTestPickupOrder(t, customerToken, merchantA.StoreID, latteA,
		[]uint64{latteOpts["中杯"], latteOpts["热"]}, "")
	old := createTestPickupOrder(t, customerToken, merchantA.StoreID, latteA,
		[]uint64{latteOpts["中杯"], latteOpts["热"]}, "")
	setOrderFixture(t, p1.ID, analyticsDayAt(today, 0, 9), "completed")
	setOrderFixture(t, p2.ID, analyticsDayAt(today, -2, 9), "pending_accept")
	setOrderFixture(t, p3.ID, analyticsDayAt(today, -5, 9), "completed")
	setOrderFixture(t, cancelled.ID, analyticsDayAt(today, -1, 9), "cancelled")
	setOrderFixture(t, old.ID, analyticsDayAt(today, -10, 9), "completed")

	b1 := createPickupOrderQty(t, customerToken, merchantB.StoreID, matchaB,
		[]uint64{matchaOpts["中杯"], matchaOpts["热"]}, 1, "")
	b2 := createPickupOrderQty(t, customerToken, merchantB.StoreID, cocoaB,
		[]uint64{cocoaOpts["中杯"], cocoaOpts["正常冰"]}, 1, "")
	bCancel := createPickupOrderQty(t, customerToken, merchantB.StoreID, matchaB,
		[]uint64{matchaOpts["中杯"], matchaOpts["热"]}, 1, "")
	setOrderFixture(t, b1.ID, analyticsDayAt(today, -1, 10), "completed")
	setOrderFixture(t, b2.ID, analyticsDayAt(today, -3, 9), "pending_accept")
	setOrderFixture(t, bCancel.ID, analyticsDayAt(today, 0, 10), "cancelled")

	t.Run("platform overview requires platform admin token and validates period", func(t *testing.T) {
		if status, env, _ := fetchPlatformOverview(t, "", "?period=7"); status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("anonymous overview want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env, _ := fetchPlatformOverview(t, tokenA, "?period=7"); status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("merchant token on platform overview want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env, _ := fetchPlatformOverview(t, customerToken, "?period=7"); status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("customer token on platform overview want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}
		for _, query := range []string{"?period=14", "?period=x"} {
			if status, env, _ := fetchPlatformOverview(t, adminToken, query); status != http.StatusBadRequest || env.Code != 40000 {
				t.Fatalf("%s want 400/40000, got %d/%d (%s)", query, status, env.Code, env.Message)
			}
		}
	})

	t.Run("last 7 days platform metrics across merchants", func(t *testing.T) {
		status, env, data := fetchPlatformOverview(t, adminToken, "?period=7")
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("platform overview 7d failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		start := analyticsDayAt(today, -6, 0).Format("2006-01-02")
		if data.Period != 7 || data.StartDate != start || data.EndDate != today.Format("2006-01-02") {
			t.Fatalf("unexpected platform 7d range: %+v", data)
		}
		if data.TotalAmountCents != 16800 || data.OrderCount != 5 {
			t.Fatalf("want total=16800 orders=5, got %d/%d", data.TotalAmountCents, data.OrderCount)
		}
		if data.TotalAmountChangePercent != 500 || data.OrderCountChangePercent != 400 {
			t.Fatalf("want change 500/400, got %v/%v", data.TotalAmountChangePercent, data.OrderCountChangePercent)
		}
		if data.ActiveMerchantCount != 2 || data.PendingMerchantCount != 1 {
			t.Fatalf("want active=2 pending=1, got %d/%d", data.ActiveMerchantCount, data.PendingMerchantCount)
		}

		if len(data.Trend) != 7 {
			t.Fatalf("platform trend should have 7 points, got %d", len(data.Trend))
		}
		metric := trendMap(data.Trend)
		wantTrend := map[string]int64{
			analyticsDayAt(today, -6, 0).Format("2006-01-02"): 0,
			analyticsDayAt(today, -5, 0).Format("2006-01-02"): 5600,
			analyticsDayAt(today, -4, 0).Format("2006-01-02"): 0,
			analyticsDayAt(today, -3, 0).Format("2006-01-02"): 2600,
			analyticsDayAt(today, -2, 0).Format("2006-01-02"): 2800,
			analyticsDayAt(today, -1, 0).Format("2006-01-02"): 3000,
			analyticsDayAt(today, 0, 0).Format("2006-01-02"):  2800,
		}
		for date, want := range wantTrend {
			if metric[date] != want {
				t.Fatalf("platform trend %s want %d, got %d (all=%v)", date, want, metric[date], metric)
			}
		}

		if len(data.MerchantRanking) != 2 ||
			data.MerchantRanking[0].MerchantID != merchantA.ID || data.MerchantRanking[0].MerchantName != "拾光咖啡" ||
			data.MerchantRanking[0].AmountCents != 11200 || data.MerchantRanking[0].OrderCount != 3 ||
			data.MerchantRanking[1].MerchantID != merchantB.ID || data.MerchantRanking[1].MerchantName != "山野制所" ||
			data.MerchantRanking[1].AmountCents != 5600 || data.MerchantRanking[1].OrderCount != 2 {
			t.Fatalf("unexpected merchant ranking: %+v", data.MerchantRanking)
		}

		if len(data.LatestOrders) != 3 {
			t.Fatalf("want 3 latest platform orders, got %d", len(data.LatestOrders))
		}
		if data.LatestOrders[0].ID != bCancel.ID || data.LatestOrders[0].MerchantName != "山野制所" ||
			data.LatestOrders[0].Status != "cancelled" {
			t.Fatalf("unexpected latest platform order[0]: %+v", data.LatestOrders[0])
		}
		if data.LatestOrders[1].ID != p1.ID || data.LatestOrders[1].MerchantName != "拾光咖啡" ||
			data.LatestOrders[1].Status != "completed" {
			t.Fatalf("unexpected latest platform order[1]: %+v", data.LatestOrders[1])
		}
		if data.LatestOrders[2].ID != b1.ID || data.LatestOrders[2].MerchantName != "山野制所" {
			t.Fatalf("unexpected latest platform order[2]: %+v", data.LatestOrders[2])
		}
	})

	t.Run("last 30 days platform totals and zero previous period", func(t *testing.T) {
		status, env, data := fetchPlatformOverview(t, adminToken, "?period=30")
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("platform overview 30d failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		if data.Period != 30 || data.StartDate != analyticsDayAt(today, -29, 0).Format("2006-01-02") {
			t.Fatalf("unexpected platform 30d range: %+v", data)
		}
		if data.TotalAmountCents != 19600 || data.OrderCount != 6 {
			t.Fatalf("want 30d total=19600 orders=6, got %d/%d", data.TotalAmountCents, data.OrderCount)
		}
		if data.TotalAmountChangePercent != 0 || data.OrderCountChangePercent != 0 {
			t.Fatalf("zero previous period should yield 0%% change, got %v/%v",
				data.TotalAmountChangePercent, data.OrderCountChangePercent)
		}
		if len(data.Trend) != 30 {
			t.Fatalf("30d platform trend should have 30 points, got %d", len(data.Trend))
		}
		var sum int64
		for _, point := range data.Trend {
			sum += point.AmountCents
		}
		if sum != 19600 {
			t.Fatalf("30d platform trend sum want 19600, got %d", sum)
		}
		if data.ActiveMerchantCount != 2 || data.PendingMerchantCount != 1 {
			t.Fatalf("current merchant counts should not depend on period: %+v", data)
		}
	})
}

func TestOverviewCachingAndInvalidation(t *testing.T) {
	resetData(t)
	clearStatsCache(t)
	adminToken := loginPlatformAdmin(t)

	merchant, token, latte, americano := setupMerchantWithProducts(t, adminToken, "analytics_cache_owner", "拾光咖啡", "静安寺店", 400)
	latteOpts := optionIDMap(t, latte.ID)
	customerToken, _ := loginTestCustomer(t, uniquePhone())

	pending := createTestPickupOrder(t, customerToken, merchant.StoreID, latte,
		[]uint64{latteOpts["中杯"], latteOpts["热"]}, "")
	today := time.Now().In(testLoc).Format("20060102")

	merchantKey := fmt.Sprintf("stats:merchant:%d:7:%s", merchant.ID, today)
	platformKey := fmt.Sprintf("stats:platform:7:%s", today)

	status, env, overview := fetchMerchantOverview(t, token, "?period=7")
	if status != http.StatusOK || env.Code != 0 || overview.RevenueCents != 2800 ||
		overview.OrderCount != 1 || overview.PendingCount != 1 || overview.OnSaleCount != 2 {
		t.Fatalf("initial merchant overview unexpected: %d/%d %+v", status, env.Code, overview)
	}
	if cached, err := testApp.Redis.Get(merchantKey); err != nil || cached == "" {
		t.Fatalf("merchant overview cache should be written: val=%q err=%v", cached, err)
	}
	status, env, platform := fetchPlatformOverview(t, adminToken, "?period=7")
	if status != http.StatusOK || env.Code != 0 || platform.TotalAmountCents != 2800 || platform.OrderCount != 1 {
		t.Fatalf("initial platform overview unexpected: %d/%d %+v", status, env.Code, platform)
	}
	if cached, err := testApp.Redis.Get(platformKey); err != nil || cached == "" {
		t.Fatalf("platform overview cache should be written: val=%q err=%v", cached, err)
	}

	// 直接改库但不清缓存，验证命中 60 秒缓存
	if _, err := testDB.Exec(`UPDATE orders SET total_amount_cents = 9999 WHERE id = ?`, pending.ID); err != nil {
		t.Fatalf("tamper order total: %v", err)
	}
	_, _, cachedOverview := fetchMerchantOverview(t, token, "?period=7")
	if cachedOverview.RevenueCents != 2800 {
		t.Fatalf("overview should hit redis cache, got revenue=%d", cachedOverview.RevenueCents)
	}
	// 还原数据
	if _, err := testDB.Exec(`UPDATE orders SET total_amount_cents = 2800 WHERE id = ?`, pending.ID); err != nil {
		t.Fatalf("restore order total: %v", err)
	}

	// 订单状态变更后缓存失效，待接单数即时变化
	if status, env := merchantOrderAction(t, token, pending.ID, "accept"); status != http.StatusOK || env.Code != 0 {
		t.Fatalf("accept pending order failed: %d/%d (%s)", status, env.Code, env.Message)
	}
	if cached, _ := testApp.Redis.Get(merchantKey); cached != "" {
		t.Fatalf("merchant cache should be invalidated after status change")
	}
	_, _, afterAccept := fetchMerchantOverview(t, token, "?period=7")
	if afterAccept.PendingCount != 0 || afterAccept.RevenueCents != 2800 || afterAccept.OrderCount != 1 {
		t.Fatalf("overview should refresh after status change: %+v", afterAccept)
	}

	// 商品状态变更后缓存失效，在售商品数即时变化
	if status, env := requestJSON(t, http.MethodPatch, fmt.Sprintf("/api/merchant/v1/products/%d/status", americano.ID),
		token, map[string]string{"status": "off_shelf"}); status != http.StatusOK || env.Code != 0 {
		t.Fatalf("off-shelf product failed: %d/%d (%s)", status, env.Code, env.Message)
	}
	_, _, afterOffShelf := fetchMerchantOverview(t, token, "?period=7")
	if afterOffShelf.OnSaleCount != 1 {
		t.Fatalf("on_sale_count should refresh after product status change, got %d", afterOffShelf.OnSaleCount)
	}
	if status, env := requestJSON(t, http.MethodPatch, fmt.Sprintf("/api/merchant/v1/products/%d/status", americano.ID),
		token, map[string]string{"status": "on_sale"}); status != http.StatusOK || env.Code != 0 {
		t.Fatalf("re-enable product failed: %d/%d (%s)", status, env.Code, env.Message)
	}
	_, _, afterOnSale := fetchMerchantOverview(t, token, "?period=7")
	if afterOnSale.OnSaleCount != 2 {
		t.Fatalf("on_sale_count should restore to 2, got %d", afterOnSale.OnSaleCount)
	}

	// 新订单创建后缓存失效，营业额与订单数即时变化
	newOrder := createTestPickupOrder(t, customerToken, merchant.StoreID, latte,
		[]uint64{latteOpts["中杯"], latteOpts["热"]}, "")
	_ = newOrder
	_, _, afterNewOrder := fetchMerchantOverview(t, token, "?period=7")
	if afterNewOrder.OrderCount != 2 || afterNewOrder.RevenueCents != 5600 || afterNewOrder.PendingCount != 1 {
		t.Fatalf("overview should refresh after new order: %+v", afterNewOrder)
	}
	_, _, platformAfterNew := fetchPlatformOverview(t, adminToken, "?period=7")
	if platformAfterNew.OrderCount != 2 || platformAfterNew.TotalAmountCents != 5600 {
		t.Fatalf("platform overview should refresh after new order: %+v", platformAfterNew)
	}

	// 商家审核状态变更后平台缓存失效：待审核/营业商家数即时变化
	pendingMerchant := createMerchant(t, adminToken, sampleMerchantPayload("analytics_cache_owner_c"))
	_, _, platformAfterCreate := fetchPlatformOverview(t, adminToken, "?period=7")
	if platformAfterCreate.ActiveMerchantCount != 1 || platformAfterCreate.PendingMerchantCount != 1 {
		t.Fatalf("platform merchant counts after create unexpected: %+v", platformAfterCreate)
	}
	if status, env := merchantAction(t, adminToken, pendingMerchant.ID, "approve"); status != http.StatusOK || env.Code != 0 {
		t.Fatalf("approve merchant failed: %d/%d (%s)", status, env.Code, env.Message)
	}
	_, _, platformAfterApprove := fetchPlatformOverview(t, adminToken, "?period=7")
	if platformAfterApprove.ActiveMerchantCount != 2 || platformAfterApprove.PendingMerchantCount != 0 {
		t.Fatalf("platform merchant counts after approve unexpected: %+v", platformAfterApprove)
	}
}
