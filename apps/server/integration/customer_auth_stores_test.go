package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"
)

func uniquePhone() string {
	return fmt.Sprintf("138%08d", time.Now().UnixNano()%100000000)
}

func sendLoginCode(t *testing.T, phone string) (int, envelope) {
	t.Helper()
	return requestJSON(t, http.MethodPost, "/api/customer/v1/auth/sms/send", "", map[string]string{
		"phone": phone,
	})
}

func customerLogin(t *testing.T, phone, code string) (int, envelope) {
	t.Helper()
	return requestJSON(t, http.MethodPost, "/api/customer/v1/auth/login", "", map[string]string{
		"phone": phone,
		"code":  code,
	})
}

func TestCustomerSMSLoginAndProfile(t *testing.T) {
	resetData(t)

	t.Run("invalid phone number is rejected", func(t *testing.T) {
		status, env := sendLoginCode(t, "12345")
		if status != http.StatusBadRequest || env.Code != 40000 {
			t.Fatalf("want 400/40000, got %d/%d (%s)", status, env.Code, env.Message)
		}
	})

	phone := uniquePhone()

	t.Run("send code stores mock code in redis and rate limits", func(t *testing.T) {
		status, env := sendLoginCode(t, phone)
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("send code failed: status=%d code=%d message=%s", status, env.Code, env.Message)
		}
		var data struct {
			ExpiresIn int `json:"expires_in"`
		}
		if err := json.Unmarshal(env.Data, &data); err != nil {
			t.Fatalf("decode send code data: %v", err)
		}
		if data.ExpiresIn != 300 {
			t.Fatalf("want expires_in=300, got %d", data.ExpiresIn)
		}

		stored, err := testApp.Redis.Get("sms:code:" + phone)
		if err != nil {
			t.Fatalf("read sms code from redis: %v", err)
		}
		if stored != "123456" {
			t.Fatalf("want mock code 123456 stored in redis, got %q", stored)
		}

		status, env = sendLoginCode(t, phone)
		if status != http.StatusTooManyRequests || env.Code != 42900 {
			t.Fatalf("second send want 429/42900, got %d/%d (%s)", status, env.Code, env.Message)
		}
	})

	t.Run("login without sending code is rejected", func(t *testing.T) {
		status, env := customerLogin(t, uniquePhone(), "123456")
		if status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}
	})

	t.Run("wrong code is rejected and correct code logs in", func(t *testing.T) {
		status, env := customerLogin(t, phone, "000000")
		if status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("wrong code want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}

		status, env = customerLogin(t, phone, "123456")
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("login failed: status=%d code=%d message=%s", status, env.Code, env.Message)
		}
		var result struct {
			Token    string `json:"token"`
			Customer struct {
				ID    uint64 `json:"id"`
				Phone string `json:"phone"`
				Name  string `json:"name"`
			} `json:"customer"`
		}
		if err := json.Unmarshal(env.Data, &result); err != nil {
			t.Fatalf("decode login result: %v", err)
		}
		if result.Token == "" || result.Customer.ID == 0 || result.Customer.Phone != phone {
			t.Fatalf("unexpected login result: %+v", result)
		}

		var count int
		if err := testDB.QueryRow(`SELECT COUNT(*) FROM customers WHERE phone = ? AND id = ?`, phone, result.Customer.ID).Scan(&count); err != nil {
			t.Fatalf("query customer: %v", err)
		}
		if count != 1 {
			t.Fatalf("customer row not created")
		}

		t.Run("profile requires customer token", func(t *testing.T) {
			status, env := requestJSON(t, http.MethodGet, "/api/customer/v1/auth/profile", result.Token, nil)
			if status != http.StatusOK || env.Code != 0 {
				t.Fatalf("profile failed: status=%d code=%d message=%s", status, env.Code, env.Message)
			}
			var profile struct {
				ID    uint64 `json:"id"`
				Phone string `json:"phone"`
			}
			if err := json.Unmarshal(env.Data, &profile); err != nil {
				t.Fatalf("decode profile: %v", err)
			}
			if profile.ID != result.Customer.ID || profile.Phone != phone {
				t.Fatalf("unexpected profile: %+v", profile)
			}

			if status, env := requestJSON(t, http.MethodGet, "/api/customer/v1/auth/profile", "", nil); status != http.StatusUnauthorized || env.Code != 40100 {
				t.Fatalf("profile without token want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
			}

			adminToken := loginPlatformAdmin(t)
			if status, env := requestJSON(t, http.MethodGet, "/api/customer/v1/auth/profile", adminToken, nil); status != http.StatusUnauthorized || env.Code != 40100 {
				t.Fatalf("admin token on customer profile want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
			}
		})

		t.Run("code is single use", func(t *testing.T) {
			status, env := customerLogin(t, phone, "123456")
			if status != http.StatusUnauthorized || env.Code != 40100 {
				t.Fatalf("reused code want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
			}
		})

		t.Run("same phone reuses existing customer", func(t *testing.T) {
			if _, err := testApp.Redis.Del("sms:limit:" + phone); err != nil {
				t.Fatalf("clear sms rate limit: %v", err)
			}
			if status, env := sendLoginCode(t, phone); status != http.StatusOK || env.Code != 0 {
				t.Fatalf("resend code failed: %d/%d (%s)", status, env.Code, env.Message)
			}
			status, env := customerLogin(t, phone, "123456")
			if status != http.StatusOK || env.Code != 0 {
				t.Fatalf("second login failed: %d/%d (%s)", status, env.Code, env.Message)
			}
			var again struct {
				Customer struct {
					ID uint64 `json:"id"`
				} `json:"customer"`
			}
			if err := json.Unmarshal(env.Data, &again); err != nil {
				t.Fatalf("decode second login: %v", err)
			}
			if again.Customer.ID != result.Customer.ID {
				t.Fatalf("same phone should reuse customer %d, got %d", result.Customer.ID, again.Customer.ID)
			}
		})
	})
}

type publicStoreItem struct {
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
}

type publicStoreListData struct {
	List  []publicStoreItem `json:"list"`
	Total int               `json:"total"`
}

func fetchPublicStores(t *testing.T, query string) (int, envelope, publicStoreListData) {
	t.Helper()
	status, env := requestJSON(t, http.MethodGet, "/api/customer/v1/stores"+query, "", nil)
	var data publicStoreListData
	if status == http.StatusOK {
		if err := json.Unmarshal(env.Data, &data); err != nil {
			t.Fatalf("decode stores: %v\ndata=%s", err, string(env.Data))
		}
	}
	return status, env, data
}

func TestCustomerPublicStoresVisibilityAndDistanceSorting(t *testing.T) {
	resetData(t)
	adminToken := loginPlatformAdmin(t)

	ratingA := 4.9
	latA, lngA := 31.2230, 121.4450
	payloadA := sampleMerchantPayload("public_owner_a")
	payloadA.Name, payloadA.ContactName, payloadA.StoreName, payloadA.StoreAddress = "拾光咖啡", "林屿", "静安寺店", "愚园路 168 号 1 层"
	payloadA.Rating, payloadA.Latitude, payloadA.Longitude = &ratingA, &latA, &lngA
	payloadA.DeliveryFeeCents, payloadA.OpenTime, payloadA.CloseTime = 400, "08:00", "20:00"
	merchantA := createApprovedMerchant(t, adminToken, payloadA)

	ratingB := 4.8
	latB, lngB := 31.2300, 121.4500
	payloadB := sampleMerchantPayload("public_owner_b")
	payloadB.Name, payloadB.ContactName, payloadB.StoreName, payloadB.StoreAddress = "山野制所", "方晓", "愚园路店", "愚园路 518 号"
	payloadB.Rating, payloadB.Latitude, payloadB.Longitude = &ratingB, &latB, &lngB
	payloadB.DeliveryFeeCents, payloadB.OpenTime, payloadB.CloseTime = 500, "08:30", "19:00"
	merchantB := createApprovedMerchant(t, adminToken, payloadB)

	// 待审核商家：不应出现
	pendingPayload := sampleMerchantPayload("public_owner_pending")
	pendingPayload.Name, pendingPayload.StoreName, pendingPayload.StoreAddress = "浅焙日记", "长乐路店", "长乐路 88 号"
	pendingMerchant := createMerchant(t, adminToken, pendingPayload)

	// 已停用商家：不应出现
	disabledPayload := sampleMerchantPayload("public_owner_disabled")
	disabledPayload.Name, disabledPayload.StoreName, disabledPayload.StoreAddress = "棕榈咖啡", "延平路店", "延平路 218 号"
	disabledMerchant := createApprovedMerchant(t, adminToken, disabledPayload)
	mustMerchantAction(t, adminToken, disabledMerchant.ID, "disable", "disabled")

	// 无坐标、无评分的营业中商家：无定位时可见，有定位时距离为 null 排在最后
	payloadE := sampleMerchantPayload("public_owner_e")
	payloadE.Name, payloadE.ContactName, payloadE.StoreName, payloadE.StoreAddress = "白昼咖啡", "陈嘉", "安福路店", "安福路 96 号"
	payloadE.Rating, payloadE.Latitude, payloadE.Longitude = nil, nil, nil
	payloadE.DeliveryFeeCents = 600
	merchantE := createApprovedMerchant(t, adminToken, payloadE)

	t.Run("without coordinates lists active stores by sort order with null distance", func(t *testing.T) {
		status, env, data := fetchPublicStores(t, "")
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("stores failed: status=%d code=%d message=%s", status, env.Code, env.Message)
		}
		if data.Total != 3 || len(data.List) != 3 {
			t.Fatalf("want 3 active stores, got total=%d len=%d", data.Total, len(data.List))
		}
		ids := []uint64{data.List[0].StoreID, data.List[1].StoreID, data.List[2].StoreID}
		wantIDs := []uint64{merchantA.StoreID, merchantB.StoreID, merchantE.StoreID}
		for i := range wantIDs {
			if ids[i] != wantIDs[i] {
				t.Fatalf("want order %v, got %v", wantIDs, ids)
			}
		}
		for _, item := range data.List {
			if item.DistanceMeters != nil {
				t.Fatalf("distance should be null without coordinates: %+v", item)
			}
		}
		for _, item := range data.List {
			if item.MerchantID == pendingMerchant.ID || item.MerchantID == disabledMerchant.ID {
				t.Fatalf("inactive merchant leaked into public stores: %+v", item)
			}
		}

		first := data.List[0]
		if first.MerchantName != "拾光咖啡" || first.StoreName != "静安寺店" || first.Address != "愚园路 168 号 1 层" ||
			first.Rating == nil || *first.Rating != 4.9 || first.DeliveryFeeCents != 400 ||
			first.OpenTime != "08:00" || first.CloseTime != "20:00" || first.Latitude == nil || first.Longitude == nil {
			t.Fatalf("unexpected public store fields: %+v", first)
		}
		if data.List[2].Rating != nil {
			t.Fatalf("store without rating should return null rating, got %v", *data.List[2].Rating)
		}
	})

	t.Run("with coordinates sorts by distance ascending and keeps stores without coordinates last", func(t *testing.T) {
		query := fmt.Sprintf("?lat=%f&lng=%f", latA, lngA)
		status, env, data := fetchPublicStores(t, query)
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("stores with coords failed: status=%d code=%d message=%s", status, env.Code, env.Message)
		}
		if len(data.List) != 3 {
			t.Fatalf("want 3 stores, got %d", len(data.List))
		}
		if data.List[0].StoreID != merchantA.StoreID || data.List[1].StoreID != merchantB.StoreID || data.List[2].StoreID != merchantE.StoreID {
			t.Fatalf("unexpected distance order: %+v", data.List)
		}
		if data.List[0].DistanceMeters == nil || *data.List[0].DistanceMeters != 0 {
			t.Fatalf("store A should be 0m from itself, got %+v", data.List[0].DistanceMeters)
		}
		if data.List[1].DistanceMeters == nil {
			t.Fatalf("store B distance missing")
		}
		if d := *data.List[1].DistanceMeters; d < 700 || d > 1100 {
			t.Fatalf("store B distance out of expected range: %d", d)
		}
		if data.List[2].DistanceMeters != nil {
			t.Fatalf("store without coordinates should have null distance, got %d", *data.List[2].DistanceMeters)
		}

		// 从 B 的坐标查询时顺序应反转
		queryB := fmt.Sprintf("?lat=%f&lng=%f", latB, lngB)
		_, _, fromB := fetchPublicStores(t, queryB)
		if fromB.List[0].StoreID != merchantB.StoreID || fromB.List[1].StoreID != merchantA.StoreID || fromB.List[2].StoreID != merchantE.StoreID {
			t.Fatalf("unexpected order from B: %+v", fromB.List)
		}
		if *fromB.List[1].DistanceMeters < 700 || *fromB.List[1].DistanceMeters > 1100 {
			t.Fatalf("store A distance from B out of range: %d", *fromB.List[1].DistanceMeters)
		}
	})

	t.Run("invalid coordinate parameters return 400", func(t *testing.T) {
		for _, query := range []string{"?lat=31.22", "?lng=121.44", "?lat=abc&lng=121.44", "?lat=100&lng=121.44", "?lat=31.22&lng=200"} {
			status, env, _ := fetchPublicStores(t, query)
			if status != http.StatusBadRequest || env.Code != 40000 {
				t.Fatalf("%s want 400/40000, got %d/%d (%s)", query, status, env.Code, env.Message)
			}
		}
	})
}
