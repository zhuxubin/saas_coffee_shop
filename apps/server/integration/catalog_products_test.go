package integration

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strings"
	"testing"
)

type categoryItem struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
}

type categoryListData struct {
	List  []categoryItem `json:"list"`
	Total int            `json:"total"`
}

type productItem struct {
	ID              uint64 `json:"id"`
	Name            string `json:"name"`
	FlavorNote      string `json:"flavor_note"`
	CategoryID      uint64 `json:"category_id"`
	CategoryName    string `json:"category_name"`
	BasePriceCents  int64  `json:"base_price_cents"`
	ImageURL        string `json:"image_url"`
	TemperatureType string `json:"temperature_type"`
	Status          string `json:"status"`
	Sold7d          int64  `json:"sold_7d"`
}

type productListData struct {
	List     []productItem `json:"list"`
	Total    int64         `json:"total"`
	Page     int           `json:"page"`
	PageSize int           `json:"page_size"`
}

type publicMenuItem struct {
	ID              uint64 `json:"id"`
	CategoryID      uint64 `json:"category_id"`
	Name            string `json:"name"`
	FlavorNote      string `json:"flavor_note"`
	BasePriceCents  int64  `json:"base_price_cents"`
	ImageURL        string `json:"image_url"`
	TemperatureType string `json:"temperature_type"`
}

type publicMenuData struct {
	StoreID    uint64           `json:"store_id"`
	Categories []categoryItem   `json:"categories"`
	Products   []publicMenuItem `json:"products"`
}

// tinyPNG 是 1x1 像素的合法 PNG 图片。
var tinyPNG, _ = base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAusB9Y9Zl1sAAAAASUVORK5CYII=")

func listCategories(t *testing.T, token string) (int, envelope, categoryListData) {
	t.Helper()
	status, env := requestJSON(t, http.MethodGet, "/api/merchant/v1/categories", token, nil)
	var data categoryListData
	if status == http.StatusOK {
		if err := json.Unmarshal(env.Data, &data); err != nil {
			t.Fatalf("decode categories: %v", err)
		}
	}
	return status, env, data
}

func listProducts(t *testing.T, token, query string) (int, envelope, productListData) {
	t.Helper()
	status, env := requestJSON(t, http.MethodGet, "/api/merchant/v1/products"+query, token, nil)
	var data productListData
	if status == http.StatusOK {
		if err := json.Unmarshal(env.Data, &data); err != nil {
			t.Fatalf("decode products: %v\ndata=%s", err, string(env.Data))
		}
	}
	return status, env, data
}

func productPayload(name, flavor string, categoryID uint64, priceCents int64, temp string) map[string]any {
	return map[string]any{
		"name":             name,
		"flavor_note":      flavor,
		"category_id":      categoryID,
		"base_price_cents": priceCents,
		"image_url":        "",
		"temperature_type": temp,
	}
}

func decodeProduct(t *testing.T, env envelope) productItem {
	t.Helper()
	var product productItem
	if err := json.Unmarshal(env.Data, &product); err != nil {
		t.Fatalf("decode product: %v\ndata=%s", err, string(env.Data))
	}
	return product
}

func uploadProductImage(t *testing.T, token, filename, contentType string, content []byte) (int, envelope) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, filename))
	header.Set("Content-Type", contentType)
	part, err := writer.CreatePart(header)
	if err != nil {
		t.Fatalf("create multipart part: %v", err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatalf("write multipart content: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}

	req, err := http.NewRequest(http.MethodPost, baseURL+"/api/merchant/v1/files", &body)
	if err != nil {
		t.Fatalf("build upload request: %v", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("send upload request: %v", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read upload response: %v", err)
	}
	var env envelope
	if err := json.Unmarshal(bytes.TrimSpace(raw), &env); err != nil {
		t.Fatalf("decode upload response: %v body=%s", err, string(raw))
	}
	return resp.StatusCode, env
}

func fetchPublicMenu(t *testing.T, storeID uint64) (int, envelope, publicMenuData) {
	t.Helper()
	path := fmt.Sprintf("/api/customer/v1/stores/%d/menu", storeID)
	status, env := requestJSON(t, http.MethodGet, path, "", nil)
	var data publicMenuData
	if status == http.StatusOK {
		if err := json.Unmarshal(env.Data, &data); err != nil {
			t.Fatalf("decode public menu: %v\ndata=%s", err, string(env.Data))
		}
	}
	return status, env, data
}

func TestMerchantProductsUploadAndPublicMenu(t *testing.T) {
	resetData(t)
	adminToken := loginPlatformAdmin(t)

	payload := sampleMerchantPayload("products_owner")
	payload.Name, payload.ContactName, payload.StoreName, payload.StoreAddress = "拾光咖啡", "林屿", "静安寺店", "愚园路 168 号 1 层"
	merchantA := createApprovedMerchant(t, adminToken, payload)
	merchantToken := loginMerchant(t, "products_owner", "secret123")

	_, _, categories := listCategories(t, merchantToken)
	if len(categories.List) != 3 || categories.Total != 3 {
		t.Fatalf("want 3 default categories, got %+v", categories)
	}
	names := []string{categories.List[0].Name, categories.List[1].Name, categories.List[2].Name}
	if strings.Join(names, ",") != "拿铁,美式,特调" {
		t.Fatalf("unexpected default category order: %v", names)
	}
	catLatte, catAmericano := categories.List[0].ID, categories.List[1].ID

	var uploadedURL string
	t.Run("upload image stores file and serves it", func(t *testing.T) {
		status, env := uploadProductImage(t, merchantToken, "latte.png", "image/png", tinyPNG)
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("upload failed: status=%d code=%d message=%s", status, env.Code, env.Message)
		}
		var data struct {
			FileID uint64 `json:"file_id"`
			URL    string `json:"url"`
		}
		if err := json.Unmarshal(env.Data, &data); err != nil {
			t.Fatalf("decode upload result: %v", err)
		}
		if data.FileID == 0 || !strings.HasPrefix(data.URL, "/uploads/") {
			t.Fatalf("unexpected upload result: %+v", data)
		}
		uploadedURL = data.URL

		resp, err := http.Get(baseURL + uploadedURL)
		if err != nil {
			t.Fatalf("fetch uploaded file: %v", err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != http.StatusOK || !bytes.Equal(body, tinyPNG) {
			t.Fatalf("uploaded file not served correctly: status=%d len=%d", resp.StatusCode, len(body))
		}

		var fileMerchantID, uploaderID uint64
		var uploaderType, storagePath, mimeType string
		if err := testDB.QueryRow(`SELECT merchant_id, uploader_type, uploader_id, storage_path, mime_type FROM files WHERE id = ?`, data.FileID).
			Scan(&fileMerchantID, &uploaderType, &uploaderID, &storagePath, &mimeType); err != nil {
			t.Fatalf("query uploaded file: %v", err)
		}
		if fileMerchantID != merchantA.ID || uploaderType != "merchant" || uploaderID != merchantA.OwnerUserID ||
			mimeType != "image/png" || !strings.HasSuffix(storagePath, ".png") {
			t.Fatalf("unexpected files row: merchant=%d type=%s uploader=%d mime=%s path=%s",
				fileMerchantID, uploaderType, uploaderID, mimeType, storagePath)
		}
	})

	t.Run("upload rejects non images and anonymous requests", func(t *testing.T) {
		status, env := uploadProductImage(t, merchantToken, "note.txt", "text/plain", []byte("not an image"))
		if status != http.StatusBadRequest || env.Code != 40000 {
			t.Fatalf("non-image upload want 400/40000, got %d/%d (%s)", status, env.Code, env.Message)
		}
		status, env = uploadProductImage(t, "", "latte.png", "image/png", tinyPNG)
		if status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("anonymous upload want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}
	})

	var latte, americano, matcha productItem

	t.Run("create products binds spec groups and validates input", func(t *testing.T) {
		status, env := requestJSON(t, http.MethodPost, "/api/merchant/v1/products", merchantToken,
			productPayload("燕麦拿铁", "燕麦奶 · 双份浓缩", catLatte, 2800, "hot"))
		if status != http.StatusCreated || env.Code != 0 {
			t.Fatalf("create product failed: status=%d code=%d message=%s", status, env.Code, env.Message)
		}
		latte = decodeProduct(t, env)
		if latte.ID == 0 || latte.Name != "燕麦拿铁" || latte.CategoryName != "拿铁" ||
			latte.BasePriceCents != 2800 || latte.Status != "on_sale" || latte.TemperatureType != "hot" || latte.Sold7d != 0 {
			t.Fatalf("unexpected created product: %+v", latte)
		}

		createWith := func(name, flavor string, categoryID uint64, price int64, temp string) productItem {
			status, env := requestJSON(t, http.MethodPost, "/api/merchant/v1/products", merchantToken,
				productPayload(name, flavor, categoryID, price, temp))
			if status != http.StatusCreated || env.Code != 0 {
				t.Fatalf("create %s failed: %d/%d (%s)", name, status, env.Code, env.Message)
			}
			return decodeProduct(t, env)
		}
		americano = createWith("柚香冰美式", "西柚 · 中浅烘焙", catAmericano, 2400, "cold")
		matcha = createWith("抹茶拿铁", "宇治抹茶 · 鲜奶", catLatte, 3000, "hot")

		var groupCount int
		if err := testDB.QueryRow(`SELECT COUNT(*) FROM product_spec_groups WHERE product_id = ?`, latte.ID).Scan(&groupCount); err != nil {
			t.Fatalf("count product spec groups: %v", err)
		}
		if groupCount != 3 {
			t.Fatalf("new product should bind 3 spec groups, got %d", groupCount)
		}

		invalidCases := []struct {
			name   string
			mutate func(map[string]any)
		}{
			{name: "empty name", mutate: func(m map[string]any) { m["name"] = " " }},
			{name: "empty flavor note", mutate: func(m map[string]any) { m["flavor_note"] = "" }},
			{name: "zero price", mutate: func(m map[string]any) { m["base_price_cents"] = 0 }},
			{name: "price above maximum", mutate: func(m map[string]any) { m["base_price_cents"] = 100000 }},
			{name: "unknown category", mutate: func(m map[string]any) { m["category_id"] = 999999 }},
			{name: "invalid temperature", mutate: func(m map[string]any) { m["temperature_type"] = "warm" }},
		}
		for _, tc := range invalidCases {
			t.Run(tc.name, func(t *testing.T) {
				payload := productPayload("测试商品", "测试描述", catLatte, 2000, "hot")
				tc.mutate(payload)
				status, env := requestJSON(t, http.MethodPost, "/api/merchant/v1/products", merchantToken, payload)
				if status != http.StatusBadRequest || env.Code != 40000 {
					t.Fatalf("want 400/40000, got %d/%d (%s)", status, env.Code, env.Message)
				}
			})
		}
		var productCount int
		if err := testDB.QueryRow(`SELECT COUNT(*) FROM products WHERE merchant_id = ?`, merchantA.ID).Scan(&productCount); err != nil {
			t.Fatalf("count products: %v", err)
		}
		if productCount != 3 {
			t.Fatalf("invalid creates should not persist, got %d products", productCount)
		}
	})

	searchProduct := func(t *testing.T, token, query string) productListData {
		t.Helper()
		status, env, data := listProducts(t, token, query)
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("list products failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		return data
	}

	t.Run("list supports order search status filter pagination", func(t *testing.T) {
		all := searchProduct(t, merchantToken, "?page=1&page_size=7")
		if all.Total != 3 || len(all.List) != 3 {
			t.Fatalf("want 3 products, got total=%d len=%d", all.Total, len(all.List))
		}
		if all.List[0].ID != matcha.ID || all.List[1].ID != americano.ID || all.List[2].ID != latte.ID {
			t.Fatalf("expected newest first order, got %+v", all.List)
		}
		if all.List[2].FlavorNote != "燕麦奶 · 双份浓缩" || all.List[2].CategoryName != "拿铁" {
			t.Fatalf("unexpected product fields: %+v", all.List[2])
		}

		byKeyword := searchProduct(t, merchantToken, "?keyword=燕麦")
		if byKeyword.Total != 1 || len(byKeyword.List) != 1 || byKeyword.List[0].ID != latte.ID {
			t.Fatalf("keyword search returned %+v", byKeyword)
		}

		paged1 := searchProduct(t, merchantToken, "?page=1&page_size=2")
		paged2 := searchProduct(t, merchantToken, "?page=2&page_size=2")
		if paged1.Total != 3 || len(paged1.List) != 2 || paged2.Total != 3 || len(paged2.List) != 1 {
			t.Fatalf("unexpected pagination: p1=%+v p2=%+v", paged1, paged2)
		}
		seen := map[uint64]bool{}
		for _, item := range append(paged1.List, paged2.List...) {
			seen[item.ID] = true
		}
		if len(seen) != 3 {
			t.Fatalf("pagination did not cover all products: %v", seen)
		}
	})

	t.Run("status toggle takes effect and filters", func(t *testing.T) {
		status, env := requestJSON(t, http.MethodPatch, fmt.Sprintf("/api/merchant/v1/products/%d/status", americano.ID),
			merchantToken, map[string]string{"status": "off_shelf"})
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("toggle status failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		if decodeProduct(t, env).Status != "off_shelf" {
			t.Fatalf("status not updated in response")
		}
		off := searchProduct(t, merchantToken, "?status=off_shelf")
		on := searchProduct(t, merchantToken, "?status=on_sale")
		if off.Total != 1 || off.List[0].ID != americano.ID || on.Total != 2 {
			t.Fatalf("status filter wrong: off=%+v on=%+v", off, on)
		}

		if status, env := requestJSON(t, http.MethodPatch, fmt.Sprintf("/api/merchant/v1/products/%d/status", americano.ID),
			merchantToken, map[string]string{"status": "sold_out"}); status != http.StatusBadRequest || env.Code != 40000 {
			t.Fatalf("invalid status want 400/40000, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := requestJSON(t, http.MethodPatch, "/api/merchant/v1/products/999999/status",
			merchantToken, map[string]string{"status": "off_shelf"}); status != http.StatusNotFound || env.Code != 40400 {
			t.Fatalf("unknown product want 404/40400, got %d/%d (%s)", status, env.Code, env.Message)
		}
	})

	t.Run("edit product updates fields and validates", func(t *testing.T) {
		update := map[string]any{
			"name":             "燕麦拿铁改",
			"flavor_note":      "燕麦奶 · 三份浓缩",
			"category_id":      catAmericano,
			"base_price_cents": 3100,
			"image_url":        uploadedURL,
			"temperature_type": "both",
		}
		status, env := requestJSON(t, http.MethodPut, fmt.Sprintf("/api/merchant/v1/products/%d", latte.ID), merchantToken, update)
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("update product failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		updated := decodeProduct(t, env)
		if updated.Name != "燕麦拿铁改" || updated.FlavorNote != "燕麦奶 · 三份浓缩" ||
			updated.CategoryID != catAmericano || updated.CategoryName != "美式" ||
			updated.BasePriceCents != 3100 || updated.ImageURL != uploadedURL || updated.TemperatureType != "both" {
			t.Fatalf("unexpected updated product: %+v", updated)
		}

		invalid := map[string]any{
			"name":             "燕麦拿铁改",
			"flavor_note":      "燕麦奶 · 三份浓缩",
			"category_id":      catAmericano,
			"base_price_cents": -100,
			"image_url":        "",
			"temperature_type": "hot",
		}
		if status, env := requestJSON(t, http.MethodPut, fmt.Sprintf("/api/merchant/v1/products/%d", latte.ID),
			merchantToken, invalid); status != http.StatusBadRequest || env.Code != 40000 {
			t.Fatalf("invalid update want 400/40000, got %d/%d (%s)", status, env.Code, env.Message)
		}
	})

	t.Run("public menu only exposes on sale products of active stores", func(t *testing.T) {
		status, env, menu := fetchPublicMenu(t, merchantA.StoreID)
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("public menu failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		if menu.StoreID != merchantA.StoreID || len(menu.Categories) != 3 {
			t.Fatalf("unexpected menu store/categories: %+v", menu)
		}
		if len(menu.Products) != 2 {
			t.Fatalf("want 2 on-sale products, got %+v", menu.Products)
		}
		for _, product := range menu.Products {
			if product.ID == americano.ID {
				t.Fatalf("off-shelf product leaked into public menu")
			}
		}
		var foundLatte bool
		for _, product := range menu.Products {
			if product.ID == latte.ID {
				foundLatte = true
				if product.Name != "燕麦拿铁改" || product.FlavorNote != "燕麦奶 · 三份浓缩" ||
					product.CategoryID != catAmericano || product.BasePriceCents != 3100 ||
					product.ImageURL != uploadedURL || product.TemperatureType != "both" {
					t.Fatalf("unexpected public product: %+v", product)
				}
			}
		}
		if !foundLatte {
			t.Fatalf("on-sale product missing from public menu")
		}

		// 恢复上架后菜单出现三款商品
		if status, env := requestJSON(t, http.MethodPatch, fmt.Sprintf("/api/merchant/v1/products/%d/status", americano.ID),
			merchantToken, map[string]string{"status": "on_sale"}); status != http.StatusOK || env.Code != 0 {
			t.Fatalf("re-enable product failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		_, _, menu = fetchPublicMenu(t, merchantA.StoreID)
		if len(menu.Products) != 3 {
			t.Fatalf("want 3 on-sale products after re-enable, got %d", len(menu.Products))
		}

		// 待审核 / 已停用 / 不存在的门店菜单不可访问
		pendingPayload := sampleMerchantPayload("products_pending_owner")
		pendingMerchant := createMerchant(t, adminToken, pendingPayload)
		if status, env, _ := fetchPublicMenu(t, pendingMerchant.StoreID); status != http.StatusNotFound || env.Code != 40400 {
			t.Fatalf("pending store menu want 404/40400, got %d/%d (%s)", status, env.Code, env.Message)
		}

		disabledPayload := sampleMerchantPayload("products_disabled_owner")
		disabledMerchant := createApprovedMerchant(t, adminToken, disabledPayload)
		mustMerchantAction(t, adminToken, disabledMerchant.ID, "disable", "disabled")
		if status, env, _ := fetchPublicMenu(t, disabledMerchant.StoreID); status != http.StatusNotFound || env.Code != 40400 {
			t.Fatalf("disabled store menu want 404/40400, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env, _ := fetchPublicMenu(t, 999999); status != http.StatusNotFound || env.Code != 40400 {
			t.Fatalf("unknown store menu want 404/40400, got %d/%d (%s)", status, env.Code, env.Message)
		}
	})

	t.Run("last 7 day sales only counts valid orders", func(t *testing.T) {
		insertOrder := func(orderNo, status, pickupCode string, qty int) {
			res, err := testDB.Exec(
				`INSERT INTO orders (order_no, merchant_id, store_id, customer_id, fulfillment_mode, status, time_mode,
				 expected_start_at, expected_end_at, pickup_code, business_date, items_amount_cents, total_amount_cents)
				 VALUES (?, ?, ?, 1, 'pickup', ?, 'asap', NOW(), NOW(), ?, CURDATE(), ?, ?)`,
				orderNo, merchantA.ID, merchantA.StoreID, status, pickupCode, 3100*qty, 3100*qty)
			if err != nil {
				t.Fatalf("insert order: %v", err)
			}
			orderID, _ := res.LastInsertId()
			if _, err := testDB.Exec(
				`INSERT INTO order_items (order_id, merchant_id, store_id, product_id, product_name, unit_price_cents, qty, line_amount_cents)
				 VALUES (?, ?, ?, ?, '燕麦拿铁改', 3100, ?, ?)`,
				orderID, merchantA.ID, merchantA.StoreID, latte.ID, qty, 3100*qty); err != nil {
				t.Fatalf("insert order item: %v", err)
			}
		}
		insertOrder("20261220000001", "completed", "A001", 3)
		insertOrder("20261220000002", "cancelled", "A002", 5)

		result := searchProduct(t, merchantToken, "?keyword=燕麦")
		if result.Total != 1 || result.List[0].Sold7d != 3 {
			t.Fatalf("want sold_7d=3 excluding cancelled orders, got %+v", result.List)
		}
	})
}

func TestCatalogTenantIsolation(t *testing.T) {
	resetData(t)
	adminToken := loginPlatformAdmin(t)

	payloadA := sampleMerchantPayload("catalog_owner_a")
	payloadA.Name, payloadA.StoreName, payloadA.StoreAddress = "拾光咖啡", "静安寺店", "愚园路 168 号 1 层"
	merchantA := createApprovedMerchant(t, adminToken, payloadA)
	tokenA := loginMerchant(t, "catalog_owner_a", "secret123")

	payloadB := sampleMerchantPayload("catalog_owner_b")
	payloadB.Name, payloadB.StoreName, payloadB.StoreAddress = "山野制所", "愚园路店", "愚园路 518 号"
	merchantB := createApprovedMerchant(t, adminToken, payloadB)
	tokenB := loginMerchant(t, "catalog_owner_b", "secret123")

	_, _, catsA := listCategories(t, tokenA)
	_, _, catsB := listCategories(t, tokenB)
	if len(catsA.List) != 3 || len(catsB.List) != 3 {
		t.Fatalf("expected 3 categories per merchant")
	}
	for _, catB := range catsB.List {
		for _, catA := range catsA.List {
			if catA.ID == catB.ID {
				t.Fatalf("categories should belong to their own store: %+v %+v", catsA.List, catsB.List)
			}
		}
	}

	status, env := requestJSON(t, http.MethodPost, "/api/merchant/v1/products", tokenA,
		productPayload("燕麦拿铁", "燕麦奶 · 双份浓缩", catsA.List[0].ID, 2800, "hot"))
	if status != http.StatusCreated || env.Code != 0 {
		t.Fatalf("tenant A create product failed: %d/%d (%s)", status, env.Code, env.Message)
	}
	productA := decodeProduct(t, env)

	// 商家 B 看不到 A 的商品
	if status, env, listB := listProducts(t, tokenB, ""); status != http.StatusOK || env.Code != 0 || listB.Total != 0 || len(listB.List) != 0 {
		t.Fatalf("tenant B should see no products, got status=%d total=%d", status, listB.Total)
	}

	// 商家 B 不能编辑或上下架 A 的商品
	update := productPayload("越权修改", "越权修改", catsB.List[0].ID, 9900, "hot")
	if status, env := requestJSON(t, http.MethodPut, fmt.Sprintf("/api/merchant/v1/products/%d", productA.ID), tokenB, update); status != http.StatusNotFound || env.Code != 40400 {
		t.Fatalf("cross-tenant update want 404/40400, got %d/%d (%s)", status, env.Code, env.Message)
	}
	if status, env := requestJSON(t, http.MethodPatch, fmt.Sprintf("/api/merchant/v1/products/%d/status", productA.ID), tokenB,
		map[string]string{"status": "off_shelf"}); status != http.StatusNotFound || env.Code != 40400 {
		t.Fatalf("cross-tenant status want 404/40400, got %d/%d (%s)", status, env.Code, env.Message)
	}

	// 商家 B 创建商品不能使用 A 的分类
	if status, env := requestJSON(t, http.MethodPost, "/api/merchant/v1/products", tokenB,
		productPayload("越权分类", "测试", catsA.List[0].ID, 2000, "hot")); status != http.StatusBadRequest || env.Code != 40000 {
		t.Fatalf("cross-tenant category want 400/40000, got %d/%d (%s)", status, env.Code, env.Message)
	}

	// A 的商品未被篡改
	_, _, listA := listProducts(t, tokenA, "")
	if len(listA.List) != 1 || listA.List[0].Name != "燕麦拿铁" || listA.List[0].Status != "on_sale" {
		t.Fatalf("tenant A product altered: %+v", listA.List)
	}

	// 各自公开菜单互相隔离
	_, _, menuA := fetchPublicMenu(t, merchantA.StoreID)
	_, _, menuB := fetchPublicMenu(t, merchantB.StoreID)
	if len(menuA.Products) != 1 || menuA.Products[0].ID != productA.ID {
		t.Fatalf("menu A unexpected: %+v", menuA.Products)
	}
	if len(menuB.Products) != 0 {
		t.Fatalf("menu B should be empty, got %+v", menuB.Products)
	}
}
