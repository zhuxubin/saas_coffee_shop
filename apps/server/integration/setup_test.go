package integration

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"doppio/server/internal/app"
	"doppio/server/internal/config"

	_ "github.com/go-sql-driver/mysql"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
)

const (
	testDBName    = "doppio_test"
	mysqlHostPort = "127.0.0.1:3307"
	mysqlRootPass = "doppio_root"
	redisHost     = "127.0.0.1:6380"
)

var (
	testApp *app.App
	testDB  *sql.DB
	baseURL string
)

func TestMain(m *testing.M) {
	code, err := run(m)
	if err != nil {
		fmt.Fprintf(os.Stderr, "integration setup failed: %v\n", err)
		os.Exit(1)
	}
	os.Exit(code)
}

func run(m *testing.M) (int, error) {
	adminDSN := fmt.Sprintf("root:%s@tcp(%s)/?parseTime=true&loc=Asia%%2FShanghai&charset=utf8mb4", mysqlRootPass, mysqlHostPort)
	adminDB, err := sql.Open("mysql", adminDSN)
	if err != nil {
		return 0, fmt.Errorf("open admin mysql: %w", err)
	}
	defer adminDB.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := waitForMySQL(ctx, adminDB); err != nil {
		return 0, err
	}
	for _, stmt := range []string{
		"DROP DATABASE IF EXISTS " + testDBName,
		"CREATE DATABASE " + testDBName + " CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci",
	} {
		if _, err := adminDB.ExecContext(ctx, stmt); err != nil {
			return 0, fmt.Errorf("prepare test database: %w", err)
		}
	}

	testDSN := fmt.Sprintf("root:%s@tcp(%s)/%s?parseTime=true&loc=Asia%%2FShanghai&charset=utf8mb4", mysqlRootPass, mysqlHostPort, testDBName)
	testDB, err = sql.Open("mysql", testDSN)
	if err != nil {
		return 0, fmt.Errorf("open test mysql: %w", err)
	}
	defer testDB.Close()

	if err := applyInitSQL(ctx, testDB); err != nil {
		return 0, err
	}

	port, err := freePort()
	if err != nil {
		return 0, err
	}

	uploadDir, err := os.MkdirTemp("", "doppio-test-uploads-*")
	if err != nil {
		return 0, fmt.Errorf("create upload dir: %w", err)
	}
	defer os.RemoveAll(uploadDir)

	cfg := config.Config{
		RestConf: rest.RestConf{
			ServiceConf: service.ServiceConf{
				Name: "coffee-api-test",
				Log:  logx.LogConf{Mode: "console", Level: "error", Encoding: "plain"},
			},
			Host:     "127.0.0.1",
			Port:     port,
			Timeout:  5000,
			MaxBytes: 5242880,
		},
		MySQL: config.MySQLConf{DataSource: testDSN},
		Redis: redis.RedisConf{Host: redisHost, Type: "node"},
		Auth: config.AuthConf{
			AdminSecret:           "test-admin-secret",
			AdminTokenTTLHours:    1,
			MerchantSecret:        "test-merchant-secret",
			MerchantTokenTTLHours: 1,
			CustomerSecret:        "test-customer-secret",
			CustomerTokenTTLHours: 1,
		},
		Storage: config.StorageConf{UploadDir: uploadDir},
	}

	testApp, err = app.New(cfg)
	if err != nil {
		return 0, fmt.Errorf("init app: %w", err)
	}
	go testApp.Server.Start()
	defer func() {
		testApp.Server.Stop()
		testApp.Close()
	}()

	baseURL = fmt.Sprintf("http://127.0.0.1:%d", port)
	if err := waitForHealth(baseURL, 15*time.Second); err != nil {
		return 0, err
	}

	return m.Run(), nil
}

func waitForMySQL(ctx context.Context, db *sql.DB) error {
	deadline := time.Now().Add(30 * time.Second)
	for {
		if err := db.PingContext(ctx); err == nil {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("mysql not reachable at %s", mysqlHostPort)
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func freePort() (int, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port, nil
}

func applyInitSQL(ctx context.Context, db *sql.DB) error {
	path := filepath.Join("..", "..", "..", "deploy", "mysql", "init.sql")
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read init.sql: %w", err)
	}

	lines := make([]string, 0)
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "--") {
			continue
		}
		lines = append(lines, line)
	}

	for _, stmt := range strings.Split(strings.Join(lines, "\n"), ";") {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("exec init.sql statement: %w\n%s", err, stmt)
		}
	}
	return nil
}

func waitForHealth(url string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	client := &http.Client{Timeout: time.Second}
	for {
		resp, err := client.Get(url + "/health")
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("server not healthy at %s", url)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

type envelope struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func requestJSON(t *testing.T, method, path, token string, body any) (int, envelope) {
	t.Helper()

	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal request body: %v", err)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, baseURL+path, reader)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("send request %s %s: %v", method, path, err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response body: %v", err)
	}

	var env envelope
	if len(bytes.TrimSpace(raw)) > 0 {
		if err := json.Unmarshal(raw, &env); err != nil {
			t.Fatalf("decode response %s: %v\nbody=%s", path, err, string(raw))
		}
	}
	return resp.StatusCode, env
}

func loginPlatformAdmin(t *testing.T) string {
	t.Helper()
	status, env := requestJSON(t, http.MethodPost, "/api/admin/v1/auth/login", "", map[string]string{
		"username": "admin",
		"password": "admin123",
	})
	if status != http.StatusOK || env.Code != 0 {
		t.Fatalf("platform admin login failed: status=%d message=%s", status, env.Message)
	}
	var data struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(env.Data, &data); err != nil || data.Token == "" {
		t.Fatalf("login response has no token: %s", string(env.Data))
	}
	return data.Token
}

// resetData 清理业务数据，保留平台管理员种子账号与规格模板。
func resetData(t *testing.T) {
	t.Helper()
	tables := []string{
		"order_status_logs", "order_items", "orders", "payments",
		"customer_favorites", "customer_addresses", "customer_identities", "customers",
		"product_spec_groups", "products", "categories", "stores", "files", "merchants",
	}
	for _, table := range tables {
		if _, err := testDB.Exec("DELETE FROM " + table); err != nil {
			t.Fatalf("clean table %s: %v", table, err)
		}
	}
	if _, err := testDB.Exec("DELETE FROM admin_users WHERE role <> 'platform_admin'"); err != nil {
		t.Fatalf("clean admin users: %v", err)
	}
}

type createMerchantPayload struct {
	Name             string   `json:"name"`
	ContactName      string   `json:"contact_name"`
	ContactPhone     string   `json:"contact_phone"`
	OwnerUsername    string   `json:"owner_username"`
	OwnerPassword    string   `json:"owner_password"`
	StoreName        string   `json:"store_name"`
	StoreAddress     string   `json:"store_address"`
	OpenTime         string   `json:"open_time"`
	CloseTime        string   `json:"close_time"`
	DeliveryFeeCents int64    `json:"delivery_fee_cents"`
	Rating           *float64 `json:"rating"`
	Latitude         *float64 `json:"latitude"`
	Longitude        *float64 `json:"longitude"`
}

func sampleMerchantPayload(ownerUsername string) createMerchantPayload {
	rating := 4.9
	lat := 31.223
	lng := 121.445
	return createMerchantPayload{
		Name:             "拾光咖啡",
		ContactName:      "林屿",
		ContactPhone:     "13800000001",
		OwnerUsername:    ownerUsername,
		OwnerPassword:    "secret123",
		StoreName:        "静安寺店",
		StoreAddress:     "愚园路 168 号 1 层",
		OpenTime:         "08:00",
		CloseTime:        "20:00",
		DeliveryFeeCents: 400,
		Rating:           &rating,
		Latitude:         &lat,
		Longitude:        &lng,
	}
}

type createMerchantData struct {
	ID            uint64 `json:"id"`
	StoreID       uint64 `json:"store_id"`
	OwnerUserID   uint64 `json:"owner_user_id"`
	OwnerUsername string `json:"owner_username"`
	Status        string `json:"status"`
}

func createMerchant(t *testing.T, token string, payload createMerchantPayload) createMerchantData {
	t.Helper()
	status, env := requestJSON(t, http.MethodPost, "/api/admin/v1/merchants", token, payload)
	if status != http.StatusCreated || env.Code != 0 {
		t.Fatalf("create merchant failed: status=%d code=%d message=%s", status, env.Code, env.Message)
	}
	var data createMerchantData
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatalf("decode create merchant data: %v", err)
	}
	return data
}
