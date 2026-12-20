package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

type specOptionItem struct {
	ID              uint64 `json:"id"`
	Name            string `json:"name"`
	SpecLabel       string `json:"spec_label"`
	PriceDeltaCents int64  `json:"price_delta_cents"`
}

type specGroupItem struct {
	ID         uint64           `json:"id"`
	Code       string           `json:"code"`
	Name       string           `json:"name"`
	SelectType string           `json:"select_type"`
	Required   bool             `json:"required"`
	Options    []specOptionItem `json:"options"`
}

type publicProductDetail struct {
	ID              uint64          `json:"id"`
	MerchantID      uint64          `json:"merchant_id"`
	StoreID         uint64          `json:"store_id"`
	MerchantName    string          `json:"merchant_name"`
	StoreName       string          `json:"store_name"`
	CategoryID      uint64          `json:"category_id"`
	CategoryName    string          `json:"category_name"`
	Name            string          `json:"name"`
	FlavorNote      string          `json:"flavor_note"`
	BasePriceCents  int64           `json:"base_price_cents"`
	ImageURL        string          `json:"image_url"`
	TemperatureType string          `json:"temperature_type"`
	Status          string          `json:"status"`
	SpecGroups      []specGroupItem `json:"spec_groups"`
}

func fetchProductDetail(t *testing.T, productID uint64) (int, envelope, publicProductDetail) {
	t.Helper()
	path := fmt.Sprintf("/api/customer/v1/products/%d", productID)
	status, env := requestJSON(t, http.MethodGet, path, "", nil)
	var data publicProductDetail
	if status == http.StatusOK {
		if err := json.Unmarshal(env.Data, &data); err != nil {
			t.Fatalf("decode product detail: %v\ndata=%s", err, string(env.Data))
		}
	}
	return status, env, data
}

func optionNames(group specGroupItem) []string {
	names := make([]string, 0, len(group.Options))
	for _, option := range group.Options {
		names = append(names, option.Name)
	}
	return names
}

func groupByCode(groups []specGroupItem, code string) specGroupItem {
	for _, group := range groups {
		if group.Code == code {
			return group
		}
	}
	return specGroupItem{}
}

func TestCustomerProductDetailSpecFiltering(t *testing.T) {
	resetData(t)
	adminToken := loginPlatformAdmin(t)

	payload := sampleMerchantPayload("detail_owner")
	payload.Name, payload.ContactName, payload.StoreName, payload.StoreAddress = "拾光咖啡", "林屿", "静安寺店", "愚园路 168 号 1 层"
	merchant := createApprovedMerchant(t, adminToken, payload)
	merchantToken := loginMerchant(t, "detail_owner", "secret123")

	_, _, categories := listCategories(t, merchantToken)
	catLatte, catAmericano := categories.List[0].ID, categories.List[1].ID

	createProduct := func(name, flavor string, categoryID uint64, price int64, temp string) productItem {
		status, env := requestJSON(t, http.MethodPost, "/api/merchant/v1/products", merchantToken,
			productPayload(name, flavor, categoryID, price, temp))
		if status != http.StatusCreated || env.Code != 0 {
			t.Fatalf("create %s failed: %d/%d (%s)", name, status, env.Code, env.Message)
		}
		return decodeProduct(t, env)
	}
	hotLatte := createProduct("燕麦拿铁", "燕麦奶 · 双份浓缩", catLatte, 2800, "hot")
	coldAmericano := createProduct("柚香冰美式", "西柚 · 中浅烘焙", catAmericano, 2400, "cold")
	bothDrink := createProduct("拿铁双温", "双份浓缩 · 可选冷热", catLatte, 3000, "both")

	t.Run("hot product exposes three groups and filters temperature to hot options", func(t *testing.T) {
		status, env, detail := fetchProductDetail(t, hotLatte.ID)
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("detail failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		if detail.ID != hotLatte.ID || detail.MerchantID != merchant.ID || detail.StoreID != merchant.StoreID ||
			detail.MerchantName != "拾光咖啡" || detail.StoreName != "静安寺店" ||
			detail.CategoryID != catLatte || detail.CategoryName != "拿铁" ||
			detail.Name != "燕麦拿铁" || detail.FlavorNote != "燕麦奶 · 双份浓缩" ||
			detail.BasePriceCents != 2800 || detail.TemperatureType != "hot" || detail.Status != "on_sale" {
			t.Fatalf("unexpected detail fields: %+v", detail)
		}
		if len(detail.SpecGroups) != 3 {
			t.Fatalf("want 3 spec groups, got %+v", detail.SpecGroups)
		}
		if detail.SpecGroups[0].Code != "cup_size" || detail.SpecGroups[1].Code != "temperature" ||
			detail.SpecGroups[2].Code != "addon" {
			t.Fatalf("unexpected group order: %+v", detail.SpecGroups)
		}

		cup := detail.SpecGroups[0]
		cupNames := optionNames(cup)
		if cup.Name != "杯型" || cup.SelectType != "single" || !cup.Required {
			t.Fatalf("unexpected cup group meta: %+v", cup)
		}
		if len(cup.Options) != 3 || cupNames[0] != "中杯" || cupNames[1] != "大杯" || cupNames[2] != "超大杯" {
			t.Fatalf("unexpected cup options: %+v", cup.Options)
		}
		wantCupDelta := []int64{0, 300, 600}
		wantCupLabel := []string{"360ml", "480ml", "600ml"}
		for i, option := range cup.Options {
			if option.PriceDeltaCents != wantCupDelta[i] || option.SpecLabel != wantCupLabel[i] {
				t.Fatalf("unexpected cup option[%d]: %+v", i, option)
			}
		}

		temp := groupByCode(detail.SpecGroups, "temperature")
		tempNames := optionNames(temp)
		if temp.SelectType != "single" || len(temp.Options) != 3 ||
			tempNames[0] != "热" || tempNames[1] != "温热" || tempNames[2] != "冰" {
			t.Fatalf("hot product should show 热/温热/冰, got %+v", temp)
		}

		addon := groupByCode(detail.SpecGroups, "addon")
		addonNames := optionNames(addon)
		if addon.SelectType != "multi" || addon.Required || len(addon.Options) != 2 ||
			addonNames[0] != "加一份浓缩" || addonNames[1] != "加燕麦奶" {
			t.Fatalf("unexpected addon group: %+v", addon)
		}
		if addon.Options[0].PriceDeltaCents != 400 || addon.Options[1].PriceDeltaCents != 300 {
			t.Fatalf("unexpected addon deltas: %+v", addon.Options)
		}
	})

	t.Run("cold product filters temperature to cold options", func(t *testing.T) {
		status, env, detail := fetchProductDetail(t, coldAmericano.ID)
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("detail failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		if len(detail.SpecGroups) != 3 {
			t.Fatalf("want 3 spec groups, got %d", len(detail.SpecGroups))
		}
		temp := groupByCode(detail.SpecGroups, "temperature")
		names := optionNames(temp)
		if len(names) != 3 || names[0] != "正常冰" || names[1] != "少冰" || names[2] != "去冰" {
			t.Fatalf("cold product should show 正常冰/少冰/去冰, got %+v", names)
		}
		for _, option := range temp.Options {
			if option.PriceDeltaCents != 0 {
				t.Fatalf("temperature option should have zero delta: %+v", option)
			}
		}
	})

	t.Run("both product exposes hot and cold temperature options", func(t *testing.T) {
		status, env, detail := fetchProductDetail(t, bothDrink.ID)
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("detail failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		temp := groupByCode(detail.SpecGroups, "temperature")
		names := optionNames(temp)
		want := []string{"热", "温热", "冰", "正常冰", "少冰", "去冰"}
		if len(names) != len(want) {
			t.Fatalf("both product should show all temperature options, got %v", names)
		}
		for i := range want {
			if names[i] != want[i] {
				t.Fatalf("both product temperature options want %v, got %v", want, names)
			}
		}
	})

	t.Run("off shelf product still returns detail with status for hinting", func(t *testing.T) {
		status, env := requestJSON(t, http.MethodPatch,
			fmt.Sprintf("/api/merchant/v1/products/%d/status", coldAmericano.ID), merchantToken,
			map[string]string{"status": "off_shelf"})
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("off-shelf failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		status, env, detail := fetchProductDetail(t, coldAmericano.ID)
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("off-shelf detail should stay readable: %d/%d (%s)", status, env.Code, env.Message)
		}
		if detail.Status != "off_shelf" || detail.Name != "柚香冰美式" {
			t.Fatalf("unexpected off-shelf detail: %+v", detail)
		}
		if len(detail.SpecGroups) != 3 {
			t.Fatalf("off-shelf product should keep spec groups, got %d", len(detail.SpecGroups))
		}

		if status, env := requestJSON(t, http.MethodPatch,
			fmt.Sprintf("/api/merchant/v1/products/%d/status", coldAmericano.ID), merchantToken,
			map[string]string{"status": "on_sale"}); status != http.StatusOK || env.Code != 0 {
			t.Fatalf("re-enable failed: %d/%d (%s)", status, env.Code, env.Message)
		}
	})

	t.Run("unknown product and inactive merchant are not found", func(t *testing.T) {
		if status, env, _ := fetchProductDetail(t, 999999); status != http.StatusNotFound || env.Code != 40400 {
			t.Fatalf("unknown product want 404/40400, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := requestJSON(t, http.MethodGet, "/api/customer/v1/products/abc", "", nil); status != http.StatusBadRequest || env.Code != 40000 {
			t.Fatalf("invalid id want 400/40000, got %d/%d (%s)", status, env.Code, env.Message)
		}

		payloadB := sampleMerchantPayload("detail_owner_b")
		payloadB.Name, payloadB.StoreName, payloadB.StoreAddress = "山野制所", "愚园路店", "愚园路 518 号"
		merchantB := createApprovedMerchant(t, adminToken, payloadB)
		tokenB := loginMerchant(t, "detail_owner_b", "secret123")
		_, _, catsB := listCategories(t, tokenB)
		status, env := requestJSON(t, http.MethodPost, "/api/merchant/v1/products", tokenB,
			productPayload("可可拿铁", "可可 · 鲜奶", catsB.List[0].ID, 2900, "hot"))
		if status != http.StatusCreated || env.Code != 0 {
			t.Fatalf("create product B failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		productB := decodeProduct(t, env)

		mustMerchantAction(t, adminToken, merchantB.ID, "disable", "disabled")
		if status, env, _ := fetchProductDetail(t, productB.ID); status != http.StatusNotFound || env.Code != 40400 {
			t.Fatalf("disabled merchant product want 404/40400, got %d/%d (%s)", status, env.Code, env.Message)
		}
	})
}

type favoriteItem struct {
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

type favoriteListData struct {
	List  []favoriteItem `json:"list"`
	Total int            `json:"total"`
}

func loginTestCustomer(t *testing.T, phone string) (string, uint64) {
	t.Helper()
	if _, err := testApp.Redis.Del("sms:limit:" + phone); err != nil {
		t.Fatalf("clear sms rate limit: %v", err)
	}
	if status, env := sendLoginCode(t, phone); status != http.StatusOK || env.Code != 0 {
		t.Fatalf("send code failed: %d/%d (%s)", status, env.Code, env.Message)
	}
	status, env := customerLogin(t, phone, "123456")
	if status != http.StatusOK || env.Code != 0 {
		t.Fatalf("customer login failed: %d/%d (%s)", status, env.Code, env.Message)
	}
	var result struct {
		Token    string `json:"token"`
		Customer struct {
			ID uint64 `json:"id"`
		} `json:"customer"`
	}
	if err := json.Unmarshal(env.Data, &result); err != nil || result.Token == "" || result.Customer.ID == 0 {
		t.Fatalf("unexpected customer login data: %s", string(env.Data))
	}
	return result.Token, result.Customer.ID
}

func listFavorites(t *testing.T, token string) (int, envelope, favoriteListData) {
	t.Helper()
	status, env := requestJSON(t, http.MethodGet, "/api/customer/v1/favorites", token, nil)
	var data favoriteListData
	if status == http.StatusOK {
		if err := json.Unmarshal(env.Data, &data); err != nil {
			t.Fatalf("decode favorites: %v\ndata=%s", err, string(env.Data))
		}
	}
	return status, env, data
}

func favoritePath(productID uint64) string {
	return fmt.Sprintf("/api/customer/v1/favorites/%d", productID)
}

func TestCustomerFavorites(t *testing.T) {
	resetData(t)
	adminToken := loginPlatformAdmin(t)

	payloadA := sampleMerchantPayload("fav_owner_a")
	payloadA.Name, payloadA.ContactName, payloadA.StoreName, payloadA.StoreAddress = "拾光咖啡", "林屿", "静安寺店", "愚园路 168 号 1 层"
	merchantA := createApprovedMerchant(t, adminToken, payloadA)
	tokenA := loginMerchant(t, "fav_owner_a", "secret123")
	_, _, catsA := listCategories(t, tokenA)
	status, env := requestJSON(t, http.MethodPost, "/api/merchant/v1/products", tokenA,
		productPayload("燕麦拿铁", "燕麦奶 · 双份浓缩", catsA.List[0].ID, 2800, "hot"))
	if status != http.StatusCreated || env.Code != 0 {
		t.Fatalf("create product A failed: %d/%d (%s)", status, env.Code, env.Message)
	}
	productA := decodeProduct(t, env)

	status, env = requestJSON(t, http.MethodPost, "/api/merchant/v1/products", tokenA,
		productPayload("柚香冰美式", "西柚 · 中浅烘焙", catsA.List[1].ID, 2400, "cold"))
	if status != http.StatusCreated || env.Code != 0 {
		t.Fatalf("create product A2 failed: %d/%d (%s)", status, env.Code, env.Message)
	}
	productA2 := decodeProduct(t, env)

	payloadB := sampleMerchantPayload("fav_owner_b")
	payloadB.Name, payloadB.ContactName, payloadB.StoreName, payloadB.StoreAddress = "山野制所", "方晓", "愚园路店", "愚园路 518 号"
	merchantB := createApprovedMerchant(t, adminToken, payloadB)
	tokenB := loginMerchant(t, "fav_owner_b", "secret123")
	_, _, catsB := listCategories(t, tokenB)
	status, env = requestJSON(t, http.MethodPost, "/api/merchant/v1/products", tokenB,
		productPayload("抹茶拿铁", "宇治抹茶 · 鲜奶", catsB.List[0].ID, 3000, "hot"))
	if status != http.StatusCreated || env.Code != 0 {
		t.Fatalf("create product B failed: %d/%d (%s)", status, env.Code, env.Message)
	}
	productB := decodeProduct(t, env)

	customerToken, customerID := loginTestCustomer(t, uniquePhone())
	otherToken, otherID := loginTestCustomer(t, uniquePhone())

	t.Run("favorites require customer token", func(t *testing.T) {
		if status, env, _ := listFavorites(t, ""); status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("anonymous list want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := requestJSON(t, http.MethodPut, favoritePath(productA.ID), "", nil); status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("anonymous add want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := requestJSON(t, http.MethodDelete, favoritePath(productA.ID), "", nil); status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("anonymous remove want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := requestJSON(t, http.MethodPut, favoritePath(productA.ID), adminToken, nil); status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("admin token on favorites want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}
	})

	t.Run("empty list and idempotent add persists ownership", func(t *testing.T) {
		status, env, list := listFavorites(t, customerToken)
		if status != http.StatusOK || env.Code != 0 || list.Total != 0 || len(list.List) != 0 {
			t.Fatalf("want empty favorites, got %d/%d %+v", status, env.Code, list)
		}

		status, env = requestJSON(t, http.MethodPut, favoritePath(productA.ID), customerToken, nil)
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("add favorite failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		var added struct {
			ProductID uint64 `json:"product_id"`
			Favorited bool   `json:"favorited"`
		}
		if err := json.Unmarshal(env.Data, &added); err != nil || added.ProductID != productA.ID || !added.Favorited {
			t.Fatalf("unexpected add favorite response: %s", string(env.Data))
		}

		// 重复收藏保持幂等
		if status, env := requestJSON(t, http.MethodPut, favoritePath(productA.ID), customerToken, nil); status != http.StatusOK || env.Code != 0 {
			t.Fatalf("repeat add favorite failed: %d/%d (%s)", status, env.Code, env.Message)
		}

		var count int
		var rowMerchantID, rowStoreID, rowCustomerID uint64
		if err := testDB.QueryRow(
			`SELECT customer_id, merchant_id, store_id FROM customer_favorites WHERE product_id = ?`, productA.ID).
			Scan(&rowCustomerID, &rowMerchantID, &rowStoreID); err != nil {
			t.Fatalf("query favorite row: %v", err)
		}
		if err := testDB.QueryRow(
			`SELECT COUNT(*) FROM customer_favorites WHERE customer_id = ? AND product_id = ?`, customerID, productA.ID).
			Scan(&count); err != nil {
			t.Fatalf("count favorites: %v", err)
		}
		if count != 1 || rowCustomerID != customerID || rowMerchantID != merchantA.ID || rowStoreID != merchantA.StoreID {
			t.Fatalf("unexpected favorite row: count=%d customer=%d merchant=%d store=%d",
				count, rowCustomerID, rowMerchantID, rowStoreID)
		}
	})

	t.Run("favorites list shows cross store products with ownership", func(t *testing.T) {
		if status, env := requestJSON(t, http.MethodPut, favoritePath(productB.ID), customerToken, nil); status != http.StatusOK || env.Code != 0 {
			t.Fatalf("add cross-store favorite failed: %d/%d (%s)", status, env.Code, env.Message)
		}

		status, env, list := listFavorites(t, customerToken)
		if status != http.StatusOK || env.Code != 0 || list.Total != 2 || len(list.List) != 2 {
			t.Fatalf("want 2 favorites, got %d/%d %+v", status, env.Code, list)
		}
		newest := list.List[0]
		if newest.ProductID != productB.ID || newest.MerchantID != merchantB.ID || newest.StoreID != merchantB.StoreID ||
			newest.MerchantName != "山野制所" || newest.StoreName != "愚园路店" ||
			newest.Name != "抹茶拿铁" || newest.FlavorNote != "宇治抹茶 · 鲜奶" ||
			newest.BasePriceCents != 3000 || newest.TemperatureType != "hot" || newest.Status != "on_sale" {
			t.Fatalf("unexpected cross-store favorite: %+v", newest)
		}
		older := list.List[1]
		if older.ProductID != productA.ID || older.MerchantID != merchantA.ID || older.StoreID != merchantA.StoreID ||
			older.MerchantName != "拾光咖啡" || older.StoreName != "静安寺店" || older.Name != "燕麦拿铁" {
			t.Fatalf("unexpected store A favorite: %+v", older)
		}
	})

	t.Run("off shelf favorites remain listed with status", func(t *testing.T) {
		status, env := requestJSON(t, http.MethodPatch,
			fmt.Sprintf("/api/merchant/v1/products/%d/status", productB.ID), tokenB,
			map[string]string{"status": "off_shelf"})
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("off-shelf product B failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		_, _, list := listFavorites(t, customerToken)
		if len(list.List) != 2 || list.List[0].ProductID != productB.ID || list.List[0].Status != "off_shelf" {
			t.Fatalf("off-shelf favorite should keep status, got %+v", list.List)
		}
	})

	t.Run("favorites are isolated between customers", func(t *testing.T) {
		if status, env, list := listFavorites(t, otherToken); status != http.StatusOK || env.Code != 0 || list.Total != 0 {
			t.Fatalf("other customer should see no favorites, got %+v", list)
		}
		if status, env := requestJSON(t, http.MethodPut, favoritePath(productA2.ID), otherToken, nil); status != http.StatusOK || env.Code != 0 {
			t.Fatalf("other customer add failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		// 其他顾客删除不了 customer1 的收藏
		if status, env := requestJSON(t, http.MethodDelete, favoritePath(productA.ID), otherToken, nil); status != http.StatusOK || env.Code != 0 {
			t.Fatalf("other customer delete failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		_, _, list := listFavorites(t, customerToken)
		if len(list.List) != 2 {
			t.Fatalf("customer1 favorites should be untouched, got %+v", list.List)
		}
		_, _, otherList := listFavorites(t, otherToken)
		if otherList.Total != 1 || otherList.List[0].ProductID != productA2.ID {
			t.Fatalf("other customer favorites unexpected: %+v", otherList)
		}
		var otherRowCustomerID uint64
		if err := testDB.QueryRow(`SELECT customer_id FROM customer_favorites WHERE product_id = ?`, productA2.ID).Scan(&otherRowCustomerID); err != nil {
			t.Fatalf("query other favorite: %v", err)
		}
		if otherRowCustomerID != otherID {
			t.Fatalf("other favorite row belongs to %d, want %d", otherRowCustomerID, otherID)
		}
	})

	t.Run("remove favorite is idempotent and persists", func(t *testing.T) {
		status, env := requestJSON(t, http.MethodDelete, favoritePath(productA.ID), customerToken, nil)
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("remove favorite failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		var removed struct {
			ProductID uint64 `json:"product_id"`
			Favorited bool   `json:"favorited"`
		}
		if err := json.Unmarshal(env.Data, &removed); err != nil || removed.ProductID != productA.ID || removed.Favorited {
			t.Fatalf("unexpected remove favorite response: %s", string(env.Data))
		}
		if status, env := requestJSON(t, http.MethodDelete, favoritePath(productA.ID), customerToken, nil); status != http.StatusOK || env.Code != 0 {
			t.Fatalf("repeat remove favorite failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		_, _, list := listFavorites(t, customerToken)
		if list.Total != 1 || len(list.List) != 1 || list.List[0].ProductID != productB.ID {
			t.Fatalf("want only product B left, got %+v", list.List)
		}
		var count int
		if err := testDB.QueryRow(`SELECT COUNT(*) FROM customer_favorites WHERE customer_id = ? AND product_id = ?`, customerID, productA.ID).Scan(&count); err != nil {
			t.Fatalf("count removed favorite: %v", err)
		}
		if count != 0 {
			t.Fatalf("favorite row not deleted")
		}
	})

	t.Run("favoriting unknown or inactive products is rejected", func(t *testing.T) {
		if status, env := requestJSON(t, http.MethodPut, favoritePath(999999), customerToken, nil); status != http.StatusNotFound || env.Code != 40400 {
			t.Fatalf("unknown product favorite want 404/40400, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := requestJSON(t, http.MethodPut, "/api/customer/v1/favorites/abc", customerToken, nil); status != http.StatusBadRequest || env.Code != 40000 {
			t.Fatalf("invalid product id want 400/40000, got %d/%d (%s)", status, env.Code, env.Message)
		}

		mustMerchantAction(t, adminToken, merchantB.ID, "disable", "disabled")
		if status, env := requestJSON(t, http.MethodPut, favoritePath(productB.ID), customerToken, nil); status != http.StatusNotFound || env.Code != 40400 {
			t.Fatalf("disabled merchant favorite want 404/40400, got %d/%d (%s)", status, env.Code, env.Message)
		}
		var count int
		if err := testDB.QueryRow(`SELECT COUNT(*) FROM customer_favorites WHERE product_id = 999999`).Scan(&count); err != nil {
			t.Fatalf("count unknown favorites: %v", err)
		}
		if count != 0 {
			t.Fatalf("rejected favorites should not persist")
		}
	})
}
