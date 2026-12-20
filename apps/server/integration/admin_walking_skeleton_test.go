package integration

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"doppio/server/internal/security"
)

type merchantListItem struct {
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

type merchantListData struct {
	List     []merchantListItem `json:"list"`
	Total    int64              `json:"total"`
	Page     int                `json:"page"`
	PageSize int                `json:"page_size"`
}

func listMerchants(t *testing.T, token, query string) (int, envelope, merchantListData) {
	t.Helper()
	status, env := requestJSON(t, http.MethodGet, "/api/admin/v1/merchants"+query, token, nil)
	var data merchantListData
	if status == http.StatusOK {
		if err := json.Unmarshal(env.Data, &data); err != nil {
			t.Fatalf("decode merchant list: %v\ndata=%s", err, string(env.Data))
		}
	}
	return status, env, data
}

func TestPlatformAdminLogin(t *testing.T) {
	resetData(t)

	t.Run("reject wrong password", func(t *testing.T) {
		status, env := requestJSON(t, http.MethodPost, "/api/admin/v1/auth/login", "", map[string]string{
			"username": "admin",
			"password": "wrong-password",
		})
		if status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}
	})

	t.Run("reject empty credentials", func(t *testing.T) {
		status, env := requestJSON(t, http.MethodPost, "/api/admin/v1/auth/login", "", map[string]string{})
		if status != http.StatusBadRequest || env.Code != 40000 {
			t.Fatalf("want 400/40000, got %d/%d (%s)", status, env.Code, env.Message)
		}
	})

	t.Run("login and read profile", func(t *testing.T) {
		token := loginPlatformAdmin(t)

		status, env := requestJSON(t, http.MethodGet, "/api/admin/v1/auth/profile", token, nil)
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("profile failed: status=%d code=%d message=%s", status, env.Code, env.Message)
		}
		var admin struct {
			ID         uint64  `json:"id"`
			Username   string  `json:"username"`
			Name       string  `json:"name"`
			Role       string  `json:"role"`
			MerchantID *uint64 `json:"merchant_id"`
			Status     string  `json:"status"`
		}
		if err := json.Unmarshal(env.Data, &admin); err != nil {
			t.Fatalf("decode profile: %v", err)
		}
		if admin.Username != "admin" || admin.Role != security.RolePlatformAdmin || admin.Name != "平台管理员" || admin.MerchantID != nil || admin.Status != "enabled" {
			t.Fatalf("unexpected admin profile: %+v", admin)
		}
	})
}

func TestAdminRoutesRequireValidToken(t *testing.T) {
	resetData(t)

	for _, tc := range []struct {
		name  string
		token string
	}{
		{name: "no token", token: ""},
		{name: "garbage token", token: "not-a-jwt"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, path := range []string{"/api/admin/v1/auth/profile", "/api/admin/v1/merchants"} {
				status, env := requestJSON(t, http.MethodGet, path, tc.token, nil)
				if status != http.StatusUnauthorized || env.Code != 40100 {
					t.Fatalf("%s want 401/40100, got %d/%d (%s)", path, status, env.Code, env.Message)
				}
			}
		})
	}
}

func TestCreateMerchantCreatesOwnerStoreAndDefaultCategories(t *testing.T) {
	resetData(t)
	token := loginPlatformAdmin(t)

	data := createMerchant(t, token, sampleMerchantPayload("shiguang"))

	if data.ID == 0 || data.StoreID == 0 || data.OwnerUserID == 0 {
		t.Fatalf("expected generated ids, got %+v", data)
	}
	if data.Status != "pending" || data.OwnerUsername != "shiguang" {
		t.Fatalf("unexpected create response: %+v", data)
	}

	var merchantName, contactName, status string
	if err := testDB.QueryRow(`SELECT name, contact_name, status FROM merchants WHERE id = ?`, data.ID).
		Scan(&merchantName, &contactName, &status); err != nil {
		t.Fatalf("query merchant: %v", err)
	}
	if merchantName != "拾光咖啡" || contactName != "林屿" || status != "pending" {
		t.Fatalf("unexpected merchant row: %s/%s/%s", merchantName, contactName, status)
	}

	var ownerRole, ownerHash string
	var ownerMerchantID uint64
	if err := testDB.QueryRow(`SELECT role, merchant_id, password_hash FROM admin_users WHERE id = ?`, data.OwnerUserID).
		Scan(&ownerRole, &ownerMerchantID, &ownerHash); err != nil {
		t.Fatalf("query owner: %v", err)
	}
	if ownerRole != security.RoleMerchantOwner || ownerMerchantID != data.ID {
		t.Fatalf("unexpected owner row: role=%s merchant=%d", ownerRole, ownerMerchantID)
	}
	if ownerHash == "secret123" || !security.CheckPassword(ownerHash, "secret123") {
		t.Fatalf("owner password must be stored as bcrypt hash")
	}

	var storeName, storeAddress, openTime, closeTime string
	var fee int64
	var rating float64
	if err := testDB.QueryRow(`SELECT name, address, open_time, close_time, delivery_fee_cents, rating FROM stores WHERE id = ?`, data.StoreID).
		Scan(&storeName, &storeAddress, &openTime, &closeTime, &fee, &rating); err != nil {
		t.Fatalf("query store: %v", err)
	}
	if storeName != "静安寺店" || storeAddress != "愚园路 168 号 1 层" || !strings.HasPrefix(openTime, "08:00") || !strings.HasPrefix(closeTime, "20:00") || fee != 400 || rating != 4.9 {
		t.Fatalf("unexpected store row: %s/%s/%s/%s/%d/%v", storeName, storeAddress, openTime, closeTime, fee, rating)
	}

	rows, err := testDB.Query(`SELECT name FROM categories WHERE store_id = ? ORDER BY sort_order`, data.StoreID)
	if err != nil {
		t.Fatalf("query categories: %v", err)
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan category: %v", err)
		}
		names = append(names, name)
	}
	if strings.Join(names, ",") != "拿铁,美式,特调" {
		t.Fatalf("unexpected default categories: %v", names)
	}

	t.Run("merchant owner cannot use platform admin login", func(t *testing.T) {
		status, env := requestJSON(t, http.MethodPost, "/api/admin/v1/auth/login", "", map[string]string{
			"username": "shiguang",
			"password": "secret123",
		})
		if status != http.StatusForbidden || env.Code != 40300 {
			t.Fatalf("want 403/40300, got %d/%d (%s)", status, env.Code, env.Message)
		}
	})
}

func TestCreateMerchantValidationAndRollback(t *testing.T) {
	resetData(t)
	token := loginPlatformAdmin(t)

	cases := []struct {
		name   string
		mutate func(*createMerchantPayload)
	}{
		{name: "missing merchant name", mutate: func(p *createMerchantPayload) { p.Name = " " }},
		{name: "missing store name", mutate: func(p *createMerchantPayload) { p.StoreName = "" }},
		{name: "invalid owner username", mutate: func(p *createMerchantPayload) { p.OwnerUsername = "ab" }},
		{name: "short owner password", mutate: func(p *createMerchantPayload) { p.OwnerPassword = "123" }},
		{name: "closing before opening", mutate: func(p *createMerchantPayload) { p.OpenTime, p.CloseTime = "20:00", "08:00" }},
		{name: "business hours shorter than one hour", mutate: func(p *createMerchantPayload) { p.OpenTime, p.CloseTime = "08:00", "08:30" }},
		{name: "negative delivery fee", mutate: func(p *createMerchantPayload) { p.DeliveryFeeCents = -1 }},
	}

	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			payload := sampleMerchantPayload("invalid_user_" + string(rune('a'+i)))
			tc.mutate(&payload)
			status, env := requestJSON(t, http.MethodPost, "/api/admin/v1/merchants", token, payload)
			if status != http.StatusBadRequest || env.Code != 40000 {
				t.Fatalf("want 400/40000, got %d/%d (%s)", status, env.Code, env.Message)
			}
		})
	}

	assertCounts := func(t *testing.T, wantMerchants int) {
		t.Helper()
		var merchants, owners, stores int
		if err := testDB.QueryRow(`SELECT COUNT(*) FROM merchants`).Scan(&merchants); err != nil {
			t.Fatalf("count merchants: %v", err)
		}
		if err := testDB.QueryRow(`SELECT COUNT(*) FROM admin_users WHERE role = 'merchant_owner'`).Scan(&owners); err != nil {
			t.Fatalf("count owners: %v", err)
		}
		if err := testDB.QueryRow(`SELECT COUNT(*) FROM stores`).Scan(&stores); err != nil {
			t.Fatalf("count stores: %v", err)
		}
		if merchants != wantMerchants || owners != wantMerchants || stores != wantMerchants {
			t.Fatalf("expected %d merchant/owner/store, got merchants=%d owners=%d stores=%d", wantMerchants, merchants, owners, stores)
		}
	}

	assertCounts(t, 0)

	t.Run("duplicate owner username conflicts and rolls back", func(t *testing.T) {
		createMerchant(t, token, sampleMerchantPayload("shiguang"))
		assertCounts(t, 1)

		dup := sampleMerchantPayload("shiguang")
		dup.Name = "第二家咖啡"
		status, env := requestJSON(t, http.MethodPost, "/api/admin/v1/merchants", token, dup)
		if status != http.StatusConflict || env.Code != 40900 {
			t.Fatalf("want 409/40900, got %d/%d (%s)", status, env.Code, env.Message)
		}
		assertCounts(t, 1)
	})
}

func TestListMerchantsFiltersSearchAndPagination(t *testing.T) {
	resetData(t)
	token := loginPlatformAdmin(t)

	first := sampleMerchantPayload("owner_one")
	first.Name, first.ContactName, first.StoreName, first.StoreAddress = "拾光咖啡", "林屿", "静安寺店", "愚园路 168 号 1 层"
	m1 := createMerchant(t, token, first)

	second := sampleMerchantPayload("owner_two")
	second.Name, second.ContactName, second.StoreName, second.StoreAddress = "山野制所", "方晓", "愚园路店", "愚园路 518 号"
	m2 := createMerchant(t, token, second)

	third := sampleMerchantPayload("owner_three")
	third.Name, third.ContactName, third.StoreName, third.StoreAddress = "白昼咖啡", "陈嘉", "安福路店", "安福路 96 号"
	third.Rating = nil
	m3 := createMerchant(t, token, third)

	if _, err := testDB.Exec(`UPDATE merchants SET status = 'active' WHERE id = ?`, m2.ID); err != nil {
		t.Fatalf("activate merchant: %v", err)
	}
	if _, err := testDB.Exec(`UPDATE merchants SET status = 'disabled' WHERE id = ?`, m3.ID); err != nil {
		t.Fatalf("disable merchant: %v", err)
	}

	// 在售商品数只统计 on_sale 且未删除的商品
	if _, err := testDB.Exec(`INSERT INTO products (merchant_id, store_id, category_id, name, base_price_cents, status) VALUES (?, ?, 1, '燕麦拿铁', 2800, 'on_sale'), (?, ?, 1, '下架美式', 1800, 'off_shelf')`, m1.ID, m1.StoreID, m1.ID, m1.StoreID); err != nil {
		t.Fatalf("seed products: %v", err)
	}

	t.Run("default list returns all with store summary", func(t *testing.T) {
		status, env, data := listMerchants(t, token, "")
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("want 200/0, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if data.Total != 3 || len(data.List) != 3 {
			t.Fatalf("want total=3 and len=3, got total=%d len=%d", data.Total, len(data.List))
		}
		if data.Page != 1 || data.PageSize != 10 {
			t.Fatalf("unexpected pagination defaults: page=%d size=%d", data.Page, data.PageSize)
		}
		// 按创建时间倒序，最新创建的排第一
		if data.List[0].Name != "白昼咖啡" || data.List[2].Name != "拾光咖啡" {
			t.Fatalf("unexpected order: %s, %s, %s", data.List[0].Name, data.List[1].Name, data.List[2].Name)
		}

		var picked *merchantListItem
		for i := range data.List {
			if data.List[i].ID == m1.ID {
				picked = &data.List[i]
			}
		}
		if picked == nil {
			t.Fatalf("merchant 1 not found in list")
		}
		if picked.Status != "pending" || picked.ContactName != "林屿" || picked.ContactPhone != "13800000001" {
			t.Fatalf("unexpected merchant fields: %+v", picked)
		}
		if picked.StoreID == nil || *picked.StoreID != m1.StoreID || picked.StoreName != "静安寺店" || picked.StoreAddress != "愚园路 168 号 1 层" {
			t.Fatalf("unexpected store fields: %+v", picked)
		}
		if picked.OnSaleCount != 1 {
			t.Fatalf("want on_sale_count=1, got %d", picked.OnSaleCount)
		}
		if picked.OpenTime != "08:00" || picked.CloseTime != "20:00" || picked.DeliveryFeeCents != 400 || picked.Rating == nil || *picked.Rating != 4.9 {
			t.Fatalf("unexpected business fields: %+v", picked)
		}
		if picked.CreatedAt == "" {
			t.Fatalf("created_at should be formatted")
		}
		if data.List[0].Rating != nil {
			t.Fatalf("expected nil rating for merchant without rating, got %v", *data.List[0].Rating)
		}
	})

	t.Run("filter by status", func(t *testing.T) {
		for _, tc := range []struct {
			status string
			want   string
		}{
			{status: "pending", want: "拾光咖啡"},
			{status: "active", want: "山野制所"},
			{status: "disabled", want: "白昼咖啡"},
		} {
			_, _, data := listMerchants(t, token, "?status="+tc.status)
			if data.Total != 1 || len(data.List) != 1 || data.List[0].Name != tc.want {
				t.Fatalf("status=%s want %s, got total=%d list=%+v", tc.status, tc.want, data.Total, data.List)
			}
		}
	})

	t.Run("keyword matches merchant name contact or store name", func(t *testing.T) {
		for _, kw := range []string{"拾光", "方晓", "安福路店"} {
			_, _, data := listMerchants(t, token, "?keyword="+kw)
			if data.Total != 1 || len(data.List) != 1 {
				t.Fatalf("keyword=%s want 1 result, got total=%d", kw, data.Total)
			}
		}
		status, env, data := listMerchants(t, token, "?keyword=不存在的商家")
		if status != http.StatusOK || data.Total != 0 || len(data.List) != 0 {
			t.Fatalf("want empty list, got status=%d code=%d total=%d", status, env.Code, data.Total)
		}
		if !strings.Contains(string(env.Data), `"list":[]`) {
			t.Fatalf("empty list should serialize as [], got %s", string(env.Data))
		}
	})

	t.Run("pagination", func(t *testing.T) {
		_, _, page1 := listMerchants(t, token, "?page=1&page_size=2")
		if page1.Total != 3 || len(page1.List) != 2 || page1.Page != 1 || page1.PageSize != 2 {
			t.Fatalf("unexpected page1: %+v", page1)
		}
		_, _, page2 := listMerchants(t, token, "?page=2&page_size=2")
		if page2.Total != 3 || len(page2.List) != 1 || page2.Page != 2 {
			t.Fatalf("unexpected page2: %+v", page2)
		}
		names := []string{page1.List[0].Name, page1.List[1].Name, page2.List[0].Name}
		got := make(map[string]bool, len(names))
		for _, name := range names {
			got[name] = true
		}
		for _, want := range []string{"拾光咖啡", "山野制所", "白昼咖啡"} {
			if !got[want] {
				t.Fatalf("pages missing %s: %v", want, names)
			}
		}
		if len(got) != 3 {
			t.Fatalf("pages should not duplicate merchants: %v", names)
		}
	})

	t.Run("invalid query parameters return 400", func(t *testing.T) {
		for _, query := range []string{"?status=bogus", "?page=0", "?page_size=101", "?page=abc"} {
			status, env, _ := listMerchants(t, token, query)
			if status != http.StatusBadRequest || env.Code != 40000 {
				t.Fatalf("%s want 400/40000, got %d/%d (%s)", query, status, env.Code, env.Message)
			}
		}
	})
}
