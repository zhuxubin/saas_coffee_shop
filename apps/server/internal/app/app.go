package app

import (
	"context"
	"net/http"
	"time"

	"doppio/server/internal/apperr"
	"doppio/server/internal/config"
	"doppio/server/internal/database"
	"doppio/server/internal/httpx"
	"doppio/server/internal/module/account"
	"doppio/server/internal/module/analytics"
	"doppio/server/internal/module/catalog"
	"doppio/server/internal/module/merchant"
	"doppio/server/internal/module/ordering"
	"doppio/server/internal/module/shared/event"
	"doppio/server/internal/security"

	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
)

type App struct {
	Server *rest.Server
	DB     *database.DB
	Redis  *redis.Redis
}

// New 组装模块、依赖与路由，返回可启动的 HTTP 服务。
func New(c config.Config) (*App, error) {
	if c.Auth.AdminTokenTTLHours <= 0 {
		c.Auth.AdminTokenTTLHours = 24
	}
	if c.Auth.AdminSecret == "" {
		c.Auth.AdminSecret = "doppio-admin-dev-secret"
	}
	if c.Auth.MerchantTokenTTLHours <= 0 {
		c.Auth.MerchantTokenTTLHours = 24
	}
	if c.Auth.MerchantSecret == "" {
		c.Auth.MerchantSecret = "doppio-merchant-dev-secret"
	}
	if c.Auth.CustomerTokenTTLHours <= 0 {
		c.Auth.CustomerTokenTTLHours = 720
	}
	if c.Auth.CustomerSecret == "" {
		c.Auth.CustomerSecret = "doppio-customer-dev-secret"
	}

	db, err := database.Open(c.MySQL.DataSource)
	if err != nil {
		return nil, err
	}

	redisConf := c.Redis
	if redisConf.Host == "" {
		redisConf.Host = "127.0.0.1:6380"
	}
	if redisConf.Type == "" {
		redisConf.Type = "node"
	}
	rds := redis.MustNewRedis(redisConf)

	adminTokens := security.NewTokenManager(c.Auth.AdminSecret, c.Auth.AdminTokenTTLHours)
	merchantTokens := security.NewTokenManager(c.Auth.MerchantSecret, c.Auth.MerchantTokenTTLHours)
	customerTokens := security.NewTokenManager(c.Auth.CustomerSecret, c.Auth.CustomerTokenTTLHours)
	catalogSvc := catalog.NewService(db, c.Storage.UploadDir, c.Storage.AssetDir, rds)
	accountSvc := account.NewService(db, adminTokens, merchantTokens, customerTokens, rds, catalogSvc)
	merchantSvc := merchant.NewService(db, accountSvc, catalogSvc, rds)
	orderingSvc := ordering.NewService(db, rds, merchantSvc, catalogSvc, accountSvc, accountSvc, event.InProcessPublisher{})
	analyticsSvc := analytics.NewService(db, rds)

	server := rest.MustNewServer(c.RestConf)
	registerRoutes(server, routeDeps{
		account:         account.NewHandler(accountSvc),
		merchant:        merchant.NewHandler(merchantSvc),
		catalog:         catalog.NewHandler(catalogSvc),
		ordering:        ordering.NewHandler(orderingSvc),
		analytics:       analytics.NewHandler(analyticsSvc),
		adminTokens:     adminTokens,
		merchantTokens:  merchantTokens,
		customerTokens:  customerTokens,
		merchantSession: accountSvc,
		db:              db,
	})

	return &App{Server: server, DB: db, Redis: rds}, nil
}

func (a *App) Close() {
	if a.DB != nil {
		_ = a.DB.Close()
	}
}

func healthHandler(db *database.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		var one int
		if err := db.QueryRowContext(ctx, "SELECT 1").Scan(&one); err != nil {
			httpx.Fail(w, apperr.Internal("数据库不可用", err))
			return
		}
		httpx.OK(w, map[string]string{"status": "ok"})
	}
}
