package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

type storeSettingsData struct {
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

func merchantAction(t *testing.T, adminToken string, merchantID uint64, action string) (int, envelope) {
	t.Helper()
	path := fmt.Sprintf("/api/admin/v1/merchants/%d/actions", merchantID)
	return requestJSON(t, http.MethodPost, path, adminToken, map[string]string{"action": action})
}

func mustMerchantAction(t *testing.T, adminToken string, merchantID uint64, action string, wantStatus string) {
	t.Helper()
	status, env := merchantAction(t, adminToken, merchantID, action)
	if status != http.StatusOK || env.Code != 0 {
		t.Fatalf("action %s failed: status=%d code=%d message=%s", action, status, env.Code, env.Message)
	}
	var data struct {
		ID     uint64 `json:"id"`
		Status string `json:"status"`
	}
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatalf("decode action response: %v", err)
	}
	if data.ID != merchantID || data.Status != wantStatus {
		t.Fatalf("action %s want status=%s, got %+v", action, wantStatus, data)
	}
}

func loginMerchant(t *testing.T, username, password string) string {
	t.Helper()
	status, env := requestJSON(t, http.MethodPost, "/api/merchant/v1/auth/login", "", map[string]string{
		"username": username,
		"password": password,
	})
	if status != http.StatusOK || env.Code != 0 {
		t.Fatalf("merchant login failed: status=%d code=%d message=%s", status, env.Code, env.Message)
	}
	var data struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(env.Data, &data); err != nil || data.Token == "" {
		t.Fatalf("merchant login response has no token: %s", string(env.Data))
	}
	return data.Token
}

func createApprovedMerchant(t *testing.T, adminToken string, payload createMerchantPayload) createMerchantData {
	t.Helper()
	data := createMerchant(t, adminToken, payload)
	mustMerchantAction(t, adminToken, data.ID, "approve", "active")
	return data
}

func getStoreSettings(t *testing.T, token string) storeSettingsData {
	t.Helper()
	status, env := requestJSON(t, http.MethodGet, "/api/merchant/v1/store", token, nil)
	if status != http.StatusOK || env.Code != 0 {
		t.Fatalf("get store failed: status=%d code=%d message=%s", status, env.Code, env.Message)
	}
	var data storeSettingsData
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatalf("decode store settings: %v", err)
	}
	return data
}

func TestPlatformMerchantStatusActions(t *testing.T) {
	resetData(t)
	adminToken := loginPlatformAdmin(t)

	first := createMerchant(t, adminToken, sampleMerchantPayload("status_user_1"))

	mustMerchantAction(t, adminToken, first.ID, "approve", "active")
	var reviewedBy uint64
	var reviewedAt *string
	if err := testDB.QueryRow(`SELECT status, reviewed_by, CAST(reviewed_at AS CHAR) FROM merchants WHERE id = ?`, first.ID).
		Scan(new(string), &reviewedBy, &reviewedAt); err != nil {
		t.Fatalf("query reviewed merchant: %v", err)
	}
	var adminID uint64
	if err := testDB.QueryRow(`SELECT id FROM admin_users WHERE username = 'admin'`).Scan(&adminID); err != nil {
		t.Fatalf("query admin id: %v", err)
	}
	if reviewedBy != adminID || reviewedAt == nil || *reviewedAt == "" {
		t.Fatalf("review audit fields not recorded: reviewed_by=%d reviewed_at=%v", reviewedBy, reviewedAt)
	}

	_, _, activeList := listMerchants(t, adminToken, "?status=active")
	if activeList.Total != 1 || activeList.List[0].ID != first.ID {
		t.Fatalf("approved merchant not in active list: %+v", activeList)
	}

	if status, env := merchantAction(t, adminToken, first.ID, "approve"); status != http.StatusConflict || env.Code != 40900 {
		t.Fatalf("repeated approve want 409/40900, got %d/%d (%s)", status, env.Code, env.Message)
	}

	mustMerchantAction(t, adminToken, first.ID, "disable", "disabled")
	if status, env := merchantAction(t, adminToken, first.ID, "disable"); status != http.StatusConflict || env.Code != 40900 {
		t.Fatalf("repeated disable want 409/40900, got %d/%d (%s)", status, env.Code, env.Message)
	}
	if status, env := merchantAction(t, adminToken, first.ID, "reject"); status != http.StatusConflict || env.Code != 40900 {
		t.Fatalf("reject active merchant want 409/40900, got %d/%d (%s)", status, env.Code, env.Message)
	}

	mustMerchantAction(t, adminToken, first.ID, "enable", "active")
	if status, env := merchantAction(t, adminToken, first.ID, "approve"); status != http.StatusConflict || env.Code != 40900 {
		t.Fatalf("approve active merchant want 409/40900, got %d/%d (%s)", status, env.Code, env.Message)
	}

	second := createMerchant(t, adminToken, sampleMerchantPayload("status_user_2"))
	mustMerchantAction(t, adminToken, second.ID, "reject", "disabled")
	if status, env := merchantAction(t, adminToken, second.ID, "reject"); status != http.StatusConflict || env.Code != 40900 {
		t.Fatalf("repeated reject want 409/40900, got %d/%d (%s)", status, env.Code, env.Message)
	}
	if status, env := merchantAction(t, adminToken, second.ID, "approve"); status != http.StatusConflict || env.Code != 40900 {
		t.Fatalf("approve rejected merchant want 409/40900, got %d/%d (%s)", status, env.Code, env.Message)
	}
	mustMerchantAction(t, adminToken, second.ID, "enable", "active")

	if status, env := merchantAction(t, adminToken, first.ID, "launch"); status != http.StatusBadRequest || env.Code != 40000 {
		t.Fatalf("unknown action want 400/40000, got %d/%d (%s)", status, env.Code, env.Message)
	}
	if status, env := merchantAction(t, adminToken, 999999, "approve"); status != http.StatusNotFound || env.Code != 40400 {
		t.Fatalf("unknown merchant want 404/40400, got %d/%d (%s)", status, env.Code, env.Message)
	}
	if status, env := requestJSON(t, http.MethodPost, "/api/admin/v1/merchants/abc/actions", adminToken, map[string]string{"action": "approve"}); status != http.StatusBadRequest || env.Code != 40000 {
		t.Fatalf("invalid merchant id want 400/40000, got %d/%d (%s)", status, env.Code, env.Message)
	}
}

func TestMerchantOwnerLoginAndStoreSettings(t *testing.T) {
	resetData(t)
	adminToken := loginPlatformAdmin(t)

	created := createMerchant(t, adminToken, sampleMerchantPayload("shiguang"))

	t.Run("pending merchant owner cannot login", func(t *testing.T) {
		status, env := requestJSON(t, http.MethodPost, "/api/merchant/v1/auth/login", "", map[string]string{
			"username": "shiguang",
			"password": "secret123",
		})
		if status != http.StatusForbidden || env.Code != 40300 || !strings.Contains(env.Message, "审核") {
			t.Fatalf("want 403 pending message, got %d/%d (%s)", status, env.Code, env.Message)
		}
	})

	mustMerchantAction(t, adminToken, created.ID, "approve", "active")

	t.Run("wrong password is rejected", func(t *testing.T) {
		status, env := requestJSON(t, http.MethodPost, "/api/merchant/v1/auth/login", "", map[string]string{
			"username": "shiguang",
			"password": "wrong-password",
		})
		if status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}
	})

	merchantToken := loginMerchant(t, "shiguang", "secret123")

	t.Run("merchant profile", func(t *testing.T) {
		status, env := requestJSON(t, http.MethodGet, "/api/merchant/v1/auth/profile", merchantToken, nil)
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("profile failed: status=%d code=%d message=%s", status, env.Code, env.Message)
		}
		var profile struct {
			Username   string  `json:"username"`
			Name       string  `json:"name"`
			Role       string  `json:"role"`
			MerchantID *uint64 `json:"merchant_id"`
		}
		if err := json.Unmarshal(env.Data, &profile); err != nil {
			t.Fatalf("decode merchant profile: %v", err)
		}
		if profile.Username != "shiguang" || profile.Name != "林屿" || profile.Role != "merchant_owner" ||
			profile.MerchantID == nil || *profile.MerchantID != created.ID {
			t.Fatalf("unexpected merchant profile: %+v", profile)
		}
	})

	store := getStoreSettings(t, merchantToken)
	if store.MerchantID != created.ID || store.MerchantName != "拾光咖啡" || store.MerchantStatus != "active" ||
		store.ContactName != "林屿" || store.StoreID != created.StoreID || store.StoreName != "静安寺店" ||
		store.Address != "愚园路 168 号 1 层" || store.OpenTime != "08:00" || store.CloseTime != "20:00" ||
		store.DeliveryFeeCents != 400 {
		t.Fatalf("unexpected store settings: %+v", store)
	}

	t.Run("update store settings and reflect in platform list", func(t *testing.T) {
		update := map[string]any{
			"merchant_name":      "拾光咖啡",
			"store_name":         "静安寺旗舰店",
			"address":            "愚园路 168 号 2 层",
			"open_time":          "09:00",
			"close_time":         "21:30",
			"delivery_fee_cents": 650,
		}
		status, env := requestJSON(t, http.MethodPut, "/api/merchant/v1/store", merchantToken, update)
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("update store failed: status=%d code=%d message=%s", status, env.Code, env.Message)
		}
		var updated storeSettingsData
		if err := json.Unmarshal(env.Data, &updated); err != nil {
			t.Fatalf("decode updated store: %v", err)
		}
		if updated.StoreName != "静安寺旗舰店" || updated.Address != "愚园路 168 号 2 层" ||
			updated.OpenTime != "09:00" || updated.CloseTime != "21:30" || updated.DeliveryFeeCents != 650 {
			t.Fatalf("unexpected update response: %+v", updated)
		}

		refetched := getStoreSettings(t, merchantToken)
		if refetched != updated {
			t.Fatalf("refetched store differs: %+v vs %+v", refetched, updated)
		}

		var merchantName, storeName, address, openTime, closeTime string
		var fee int64
		if err := testDB.QueryRow(`SELECT m.name, s.name, s.address, CAST(s.open_time AS CHAR), CAST(s.close_time AS CHAR), s.delivery_fee_cents
			FROM merchants m JOIN stores s ON s.merchant_id = m.id WHERE m.id = ? AND s.id = ?`, created.ID, created.StoreID).
			Scan(&merchantName, &storeName, &address, &openTime, &closeTime, &fee); err != nil {
			t.Fatalf("query updated store: %v", err)
		}
		if merchantName != "拾光咖啡" || storeName != "静安寺旗舰店" || address != "愚园路 168 号 2 层" ||
			!strings.HasPrefix(openTime, "09:00") || !strings.HasPrefix(closeTime, "21:30") || fee != 650 {
			t.Fatalf("unexpected persisted store: %s/%s/%s/%s/%s/%d", merchantName, storeName, address, openTime, closeTime, fee)
		}

		_, _, list := listMerchants(t, adminToken, "?keyword=拾光")
		if list.Total != 1 || list.List[0].StoreName != "静安寺旗舰店" || list.List[0].StoreAddress != "愚园路 168 号 2 层" ||
			list.List[0].DeliveryFeeCents != 650 || list.List[0].Status != "active" {
			t.Fatalf("platform list not reflecting update: %+v", list)
		}
	})

	t.Run("invalid updates are rejected and leave data unchanged", func(t *testing.T) {
		valid := map[string]any{
			"merchant_name":      "拾光咖啡",
			"store_name":         "静安寺旗舰店",
			"address":            "愚园路 168 号 2 层",
			"open_time":          "09:00",
			"close_time":         "21:30",
			"delivery_fee_cents": 650,
		}
		cases := []struct {
			name   string
			mutate func(map[string]any)
		}{
			{name: "missing merchant name", mutate: func(m map[string]any) { m["merchant_name"] = " " }},
			{name: "missing store name", mutate: func(m map[string]any) { m["store_name"] = "" }},
			{name: "missing address", mutate: func(m map[string]any) { m["address"] = "" }},
			{name: "negative fee", mutate: func(m map[string]any) { m["delivery_fee_cents"] = -1 }},
			{name: "hours shorter than one hour", mutate: func(m map[string]any) { m["open_time"], m["close_time"] = "09:00", "09:30" }},
			{name: "closing before opening", mutate: func(m map[string]any) { m["open_time"], m["close_time"] = "21:00", "09:00" }},
			{name: "bad time format", mutate: func(m map[string]any) { m["open_time"] = "9:00" }},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				payload := make(map[string]any, len(valid))
				for k, v := range valid {
					payload[k] = v
				}
				tc.mutate(payload)
				status, env := requestJSON(t, http.MethodPut, "/api/merchant/v1/store", merchantToken, payload)
				if status != http.StatusBadRequest || env.Code != 40000 {
					t.Fatalf("want 400/40000, got %d/%d (%s)", status, env.Code, env.Message)
				}
			})
		}
		after := getStoreSettings(t, merchantToken)
		if after.StoreName != "静安寺旗舰店" || after.Address != "愚园路 168 号 2 层" || after.DeliveryFeeCents != 650 ||
			after.OpenTime != "09:00" || after.CloseTime != "21:30" {
			t.Fatalf("invalid updates changed data: %+v", after)
		}
	})

	t.Run("disabled merchant blocks login and existing sessions", func(t *testing.T) {
		mustMerchantAction(t, adminToken, created.ID, "disable", "disabled")

		for _, req := range []struct {
			method string
			path   string
			body   any
		}{
			{method: http.MethodGet, path: "/api/merchant/v1/store"},
			{method: http.MethodGet, path: "/api/merchant/v1/auth/profile"},
			{method: http.MethodPut, path: "/api/merchant/v1/store", body: map[string]any{
				"merchant_name": "拾光咖啡", "store_name": "静安寺旗舰店", "address": "愚园路 168 号 2 层",
				"open_time": "09:00", "close_time": "21:30", "delivery_fee_cents": 650,
			}},
		} {
			status, env := requestJSON(t, req.method, req.path, merchantToken, req.body)
			if status != http.StatusForbidden || env.Code != 40300 {
				t.Fatalf("%s %s want 403/40300, got %d/%d (%s)", req.method, req.path, status, env.Code, env.Message)
			}
		}

		status, env := requestJSON(t, http.MethodPost, "/api/merchant/v1/auth/login", "", map[string]string{
			"username": "shiguang",
			"password": "secret123",
		})
		if status != http.StatusForbidden || env.Code != 40300 {
			t.Fatalf("disabled merchant login want 403/40300, got %d/%d (%s)", status, env.Code, env.Message)
		}

		mustMerchantAction(t, adminToken, created.ID, "enable", "active")
		loginMerchant(t, "shiguang", "secret123")

		if _, err := testDB.Exec(`UPDATE admin_users SET status = 'disabled' WHERE id = ?`, created.OwnerUserID); err != nil {
			t.Fatalf("disable owner account: %v", err)
		}
		status, env = requestJSON(t, http.MethodGet, "/api/merchant/v1/store", merchantToken, nil)
		if status != http.StatusForbidden || env.Code != 40300 {
			t.Fatalf("disabled owner session want 403/40300, got %d/%d (%s)", status, env.Code, env.Message)
		}
		status, env = requestJSON(t, http.MethodPost, "/api/merchant/v1/auth/login", "", map[string]string{
			"username": "shiguang",
			"password": "secret123",
		})
		if status != http.StatusForbidden || env.Code != 40300 {
			t.Fatalf("disabled owner login want 403/40300, got %d/%d (%s)", status, env.Code, env.Message)
		}
	})
}

func TestMerchantTenantIsolationAndTokenBoundaries(t *testing.T) {
	resetData(t)
	adminToken := loginPlatformAdmin(t)

	payloadA := sampleMerchantPayload("owner_a")
	payloadA.Name, payloadA.ContactName, payloadA.StoreName, payloadA.StoreAddress = "拾光咖啡", "林屿", "静安寺店", "愚园路 168 号 1 层"
	merchantA := createApprovedMerchant(t, adminToken, payloadA)

	payloadB := sampleMerchantPayload("owner_b")
	payloadB.Name, payloadB.ContactName, payloadB.StoreName, payloadB.StoreAddress = "山野制所", "方晓", "愚园路店", "愚园路 518 号"
	payloadB.OpenTime, payloadB.CloseTime, payloadB.DeliveryFeeCents = "08:30", "19:00", 500
	merchantB := createApprovedMerchant(t, adminToken, payloadB)

	tokenA := loginMerchant(t, "owner_a", "secret123")
	tokenB := loginMerchant(t, "owner_b", "secret123")

	status, env := requestJSON(t, http.MethodPut, "/api/merchant/v1/store", tokenA, map[string]any{
		"merchant_name":      "拾光咖啡改",
		"store_name":         "静安寺新店",
		"address":            "愚园路 999 号",
		"open_time":          "07:00",
		"close_time":         "22:00",
		"delivery_fee_cents": 800,
	})
	if status != http.StatusOK || env.Code != 0 {
		t.Fatalf("tenant A update failed: %d/%d %s", status, env.Code, env.Message)
	}

	storeB := getStoreSettings(t, tokenB)
	if storeB.MerchantID != merchantB.ID || storeB.MerchantName != "山野制所" || storeB.StoreName != "愚园路店" ||
		storeB.Address != "愚园路 518 号" || storeB.OpenTime != "08:30" || storeB.CloseTime != "19:00" ||
		storeB.DeliveryFeeCents != 500 {
		t.Fatalf("tenant B data was modified by tenant A: %+v", storeB)
	}
	var merchantBName string
	if err := testDB.QueryRow(`SELECT name FROM merchants WHERE id = ?`, merchantB.ID).Scan(&merchantBName); err != nil {
		t.Fatalf("query merchant B: %v", err)
	}
	if merchantBName != "山野制所" {
		t.Fatalf("merchant B name changed to %s", merchantBName)
	}

	t.Run("admin and merchant tokens are not interchangeable", func(t *testing.T) {
		if status, env := requestJSON(t, http.MethodGet, "/api/merchant/v1/store", adminToken, nil); status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("admin token on merchant endpoint want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := requestJSON(t, http.MethodGet, "/api/admin/v1/merchants", tokenA, nil); status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("merchant token on admin endpoint want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := requestJSON(t, http.MethodGet, "/api/merchant/v1/store", "", nil); status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("no token on merchant endpoint want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}
	})

	t.Run("platform admin credentials cannot login to merchant workbench", func(t *testing.T) {
		status, env := requestJSON(t, http.MethodPost, "/api/merchant/v1/auth/login", "", map[string]string{
			"username": "admin",
			"password": "admin123",
		})
		if status != http.StatusForbidden || env.Code != 40300 {
			t.Fatalf("admin creds on merchant login want 403/40300, got %d/%d (%s)", status, env.Code, env.Message)
		}
	})

	_ = merchantA
}
