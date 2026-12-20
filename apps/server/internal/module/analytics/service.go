package analytics

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"strconv"
	"time"

	"doppio/server/internal/apperr"
	"doppio/server/internal/database"
	"doppio/server/internal/module/shared/statscache"
	"doppio/server/internal/txctx"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

const (
	statusCancelled = "cancelled"
	dateLayout      = "2006-01-02"
	clockLayout     = "2006-01-02 15:04:05"
)

var shanghai = time.FixedZone("Asia/Shanghai", 8*3600)

type Service struct {
	db  *database.DB
	rds *redis.Redis
	now func() time.Time
}

func NewService(db *database.DB, rds *redis.Redis) *Service {
	return &Service{
		db:  db,
		rds: rds,
		now: func() time.Time { return time.Now().In(shanghai) },
	}
}

type TrendPoint struct {
	Date        string `json:"date"`
	AmountCents int64  `json:"amount_cents"`
}

type TopProduct struct {
	ProductID uint64 `json:"product_id"`
	Name      string `json:"name"`
	ImageURL  string `json:"image_url"`
	SoldQty   int64  `json:"sold_qty"`
}

type MerchantRankingItem struct {
	MerchantID   uint64 `json:"merchant_id"`
	MerchantName string `json:"merchant_name"`
	AmountCents  int64  `json:"amount_cents"`
	OrderCount   int64  `json:"order_count"`
}

type LatestOrder struct {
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

type MerchantOverview struct {
	Period                  int           `json:"period"`
	StartDate               string        `json:"start_date"`
	EndDate                 string        `json:"end_date"`
	RevenueCents            int64         `json:"revenue_cents"`
	RevenueChangePercent    float64       `json:"revenue_change_percent"`
	OrderCount              int64         `json:"order_count"`
	OrderCountChangePercent float64       `json:"order_count_change_percent"`
	PendingCount            int64         `json:"pending_count"`
	OnSaleCount             int64         `json:"on_sale_count"`
	Trend                   []TrendPoint  `json:"trend"`
	TopProducts             []TopProduct  `json:"top_products"`
	LatestOrders            []LatestOrder `json:"latest_orders"`
}

type PlatformOverview struct {
	Period                   int                   `json:"period"`
	StartDate                string                `json:"start_date"`
	EndDate                  string                `json:"end_date"`
	TotalAmountCents         int64                 `json:"total_amount_cents"`
	TotalAmountChangePercent float64               `json:"total_amount_change_percent"`
	OrderCount               int64                 `json:"order_count"`
	OrderCountChangePercent  float64               `json:"order_count_change_percent"`
	ActiveMerchantCount      int64                 `json:"active_merchant_count"`
	PendingMerchantCount     int64                 `json:"pending_merchant_count"`
	Trend                    []TrendPoint          `json:"trend"`
	MerchantRanking          []MerchantRankingItem `json:"merchant_ranking"`
	LatestOrders             []LatestOrder         `json:"latest_orders"`
}

type periodRange struct {
	Period           int
	StartDate        time.Time
	EndDate          time.Time
	EndExclusive     time.Time
	PrevStart        time.Time
	PrevEndExclusive time.Time
	Days             []string
}

func buildPeriodRange(now time.Time, period int) (periodRange, error) {
	if period != 7 && period != 30 {
		return periodRange{}, apperr.Invalid("period 仅支持 7 或 30")
	}
	local := now.In(shanghai)
	today := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, shanghai)
	start := today.AddDate(0, 0, -(period - 1))
	endExclusive := today.AddDate(0, 0, 1)
	days := make([]string, 0, period)
	for i := 0; i < period; i++ {
		days = append(days, start.AddDate(0, 0, i).Format(dateLayout))
	}
	return periodRange{
		Period:           period,
		StartDate:        start,
		EndDate:          today,
		EndExclusive:     endExclusive,
		PrevStart:        start.AddDate(0, 0, -period),
		PrevEndExclusive: start,
		Days:             days,
	}, nil
}

// GetMerchantOverview 返回商家经营概览，结果按 (商家, 周期, 日期) 缓存 60 秒。
func (s *Service) GetMerchantOverview(ctx context.Context, merchantID uint64, period int) (*MerchantOverview, error) {
	now := s.now()
	pr, err := buildPeriodRange(now, period)
	if err != nil {
		return nil, err
	}
	key := statscache.MerchantKey(merchantID, strconv.Itoa(period), statscache.Day(now))
	var overview MerchantOverview
	if err := s.cached(ctx, key, &overview, func() error {
		return s.computeMerchantOverview(ctx, merchantID, pr, &overview)
	}); err != nil {
		return nil, err
	}
	return &overview, nil
}

func (s *Service) computeMerchantOverview(ctx context.Context, merchantID uint64, pr periodRange, out *MerchantOverview) error {
	curAmount, curCount, err := s.orderTotals(ctx, &merchantID, pr.StartDate, pr.EndExclusive)
	if err != nil {
		return err
	}
	prevAmount, prevCount, err := s.orderTotals(ctx, &merchantID, pr.PrevStart, pr.PrevEndExclusive)
	if err != nil {
		return err
	}
	trend, err := s.loadTrend(ctx, &merchantID, pr)
	if err != nil {
		return err
	}
	topProducts, err := s.loadTopProducts(ctx, merchantID, pr.StartDate, pr.EndExclusive)
	if err != nil {
		return err
	}
	latest, err := s.loadLatestOrders(ctx, &merchantID, 3)
	if err != nil {
		return err
	}
	pendingCount, err := s.countQuery(ctx,
		`SELECT COUNT(*) FROM orders WHERE merchant_id = ? AND status = 'pending_accept'`, merchantID)
	if err != nil {
		return err
	}
	onSaleCount, err := s.countQuery(ctx,
		`SELECT COUNT(*) FROM products WHERE merchant_id = ? AND deleted_at IS NULL AND status = 'on_sale'`, merchantID)
	if err != nil {
		return err
	}

	*out = MerchantOverview{
		Period:                  pr.Period,
		StartDate:               pr.StartDate.Format(dateLayout),
		EndDate:                 pr.EndDate.Format(dateLayout),
		RevenueCents:            curAmount,
		RevenueChangePercent:    changePercent(curAmount, prevAmount),
		OrderCount:              curCount,
		OrderCountChangePercent: changePercent(curCount, prevCount),
		PendingCount:            pendingCount,
		OnSaleCount:             onSaleCount,
		Trend:                   trend,
		TopProducts:             topProducts,
		LatestOrders:            latest,
	}
	return nil
}

// GetPlatformOverview 返回平台经营概览，结果按 (平台, 周期, 日期) 缓存 60 秒。
func (s *Service) GetPlatformOverview(ctx context.Context, period int) (*PlatformOverview, error) {
	now := s.now()
	pr, err := buildPeriodRange(now, period)
	if err != nil {
		return nil, err
	}
	key := statscache.PlatformKey(strconv.Itoa(period), statscache.Day(now))
	var overview PlatformOverview
	if err := s.cached(ctx, key, &overview, func() error {
		return s.computePlatformOverview(ctx, pr, &overview)
	}); err != nil {
		return nil, err
	}
	return &overview, nil
}

func (s *Service) computePlatformOverview(ctx context.Context, pr periodRange, out *PlatformOverview) error {
	curAmount, curCount, err := s.orderTotals(ctx, nil, pr.StartDate, pr.EndExclusive)
	if err != nil {
		return err
	}
	prevAmount, prevCount, err := s.orderTotals(ctx, nil, pr.PrevStart, pr.PrevEndExclusive)
	if err != nil {
		return err
	}
	trend, err := s.loadTrend(ctx, nil, pr)
	if err != nil {
		return err
	}
	ranking, err := s.loadMerchantRanking(ctx, pr.StartDate, pr.EndExclusive)
	if err != nil {
		return err
	}
	latest, err := s.loadLatestOrders(ctx, nil, 3)
	if err != nil {
		return err
	}
	activeCount, err := s.countQuery(ctx,
		`SELECT COUNT(*) FROM merchants WHERE deleted_at IS NULL AND status = 'active'`)
	if err != nil {
		return err
	}
	pendingCount, err := s.countQuery(ctx,
		`SELECT COUNT(*) FROM merchants WHERE deleted_at IS NULL AND status = 'pending'`)
	if err != nil {
		return err
	}

	*out = PlatformOverview{
		Period:                   pr.Period,
		StartDate:                pr.StartDate.Format(dateLayout),
		EndDate:                  pr.EndDate.Format(dateLayout),
		TotalAmountCents:         curAmount,
		TotalAmountChangePercent: changePercent(curAmount, prevAmount),
		OrderCount:               curCount,
		OrderCountChangePercent:  changePercent(curCount, prevCount),
		ActiveMerchantCount:      activeCount,
		PendingMerchantCount:     pendingCount,
		Trend:                    trend,
		MerchantRanking:          ranking,
		LatestOrders:             latest,
	}
	return nil
}

func (s *Service) cached(ctx context.Context, key string, dst any, compute func() error) error {
	if s.rds != nil {
		raw, err := s.rds.GetCtx(ctx, key)
		if err != nil {
			logx.Errorf("read stats cache %s failed: %v", key, err)
		} else if raw != "" {
			if err := json.Unmarshal([]byte(raw), dst); err == nil {
				return nil
			}
		}
	}
	if err := compute(); err != nil {
		return err
	}
	if s.rds != nil {
		if raw, err := json.Marshal(dst); err == nil {
			if err := s.rds.SetexCtx(ctx, key, string(raw), statscache.TTLSeconds); err != nil {
				logx.Errorf("write stats cache %s failed: %v", key, err)
			}
		}
	}
	return nil
}

func (s *Service) orderTotals(ctx context.Context, merchantID *uint64, start, end time.Time) (int64, int64, error) {
	db := txctx.From(ctx, s.db.DB)
	query := `SELECT COALESCE(SUM(total_amount_cents), 0), COUNT(*)
	          FROM orders WHERE status <> ? AND created_at >= ? AND created_at < ?`
	args := []any{statusCancelled, start, end}
	if merchantID != nil {
		query += " AND merchant_id = ?"
		args = append(args, *merchantID)
	}
	var amount, count int64
	if err := db.QueryRowContext(ctx, query, args...).Scan(&amount, &count); err != nil {
		return 0, 0, err
	}
	return amount, count, nil
}

func (s *Service) loadTrend(ctx context.Context, merchantID *uint64, pr periodRange) ([]TrendPoint, error) {
	db := txctx.From(ctx, s.db.DB)
	query := `SELECT DATE_FORMAT(created_at, '%Y-%m-%d') AS day, COALESCE(SUM(total_amount_cents), 0)
	          FROM orders WHERE status <> ? AND created_at >= ? AND created_at < ?`
	args := []any{statusCancelled, pr.StartDate, pr.EndExclusive}
	if merchantID != nil {
		query += " AND merchant_id = ?"
		args = append(args, *merchantID)
	}
	query += " GROUP BY DATE_FORMAT(created_at, '%Y-%m-%d')"

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	byDay := make(map[string]int64)
	for rows.Next() {
		var day string
		var amount int64
		if err := rows.Scan(&day, &amount); err != nil {
			return nil, err
		}
		byDay[day] = amount
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	points := make([]TrendPoint, 0, len(pr.Days))
	for _, day := range pr.Days {
		points = append(points, TrendPoint{Date: day, AmountCents: byDay[day]})
	}
	return points, nil
}

func (s *Service) loadTopProducts(ctx context.Context, merchantID uint64, start, end time.Time) ([]TopProduct, error) {
	db := txctx.From(ctx, s.db.DB)
	rows, err := db.QueryContext(ctx,
		`SELECT oi.product_id,
		        COALESCE(p.name, MAX(oi.product_name)) AS product_name,
		        COALESCE(p.image_url, '') AS image_url,
		        SUM(oi.qty) AS sold_qty
		 FROM order_items oi
		 JOIN orders o ON o.id = oi.order_id
		 LEFT JOIN products p ON p.id = oi.product_id
		 WHERE o.status <> ? AND o.merchant_id = ? AND o.created_at >= ? AND o.created_at < ?
		 GROUP BY oi.product_id, p.name, p.image_url
		 ORDER BY sold_qty DESC, oi.product_id ASC
		 LIMIT 4`, statusCancelled, merchantID, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	products := make([]TopProduct, 0)
	for rows.Next() {
		var item TopProduct
		if err := rows.Scan(&item.ProductID, &item.Name, &item.ImageURL, &item.SoldQty); err != nil {
			return nil, err
		}
		products = append(products, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return products, nil
}

func (s *Service) loadMerchantRanking(ctx context.Context, start, end time.Time) ([]MerchantRankingItem, error) {
	db := txctx.From(ctx, s.db.DB)
	rows, err := db.QueryContext(ctx,
		`SELECT o.merchant_id, m.name, SUM(o.total_amount_cents) AS amount_cents, COUNT(*) AS order_count
		 FROM orders o
		 JOIN merchants m ON m.id = o.merchant_id
		 WHERE o.status <> ? AND o.created_at >= ? AND o.created_at < ?
		 GROUP BY o.merchant_id, m.name
		 ORDER BY amount_cents DESC, o.merchant_id ASC
		 LIMIT 4`, statusCancelled, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ranking := make([]MerchantRankingItem, 0)
	for rows.Next() {
		var item MerchantRankingItem
		if err := rows.Scan(&item.MerchantID, &item.MerchantName, &item.AmountCents, &item.OrderCount); err != nil {
			return nil, err
		}
		ranking = append(ranking, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return ranking, nil
}

func (s *Service) loadLatestOrders(ctx context.Context, merchantID *uint64, limit int) ([]LatestOrder, error) {
	db := txctx.From(ctx, s.db.DB)
	query := `SELECT o.id, o.order_no, o.status, o.fulfillment_mode, o.time_mode,
	                 o.expected_start_at, o.expected_end_at, o.created_at, o.total_amount_cents,
	                 o.merchant_id, m.name, s.name,
	                 COALESCE((SELECT oi.product_name FROM order_items oi WHERE oi.order_id = o.id ORDER BY oi.id ASC LIMIT 1), '') AS first_product_name,
	                 COALESCE((SELECT SUM(oi.qty) FROM order_items oi WHERE oi.order_id = o.id), 0) AS total_qty,
	                 (SELECT COUNT(*) FROM order_items oi WHERE oi.order_id = o.id) AS item_count
	          FROM orders o
	          JOIN merchants m ON m.id = o.merchant_id
	          JOIN stores s ON s.id = o.store_id
	          WHERE 1 = 1`
	args := make([]any, 0)
	if merchantID != nil {
		query += " AND o.merchant_id = ?"
		args = append(args, *merchantID)
	}
	query += " ORDER BY o.created_at DESC, o.id DESC LIMIT ?"
	args = append(args, limit)

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	orders := make([]LatestOrder, 0)
	for rows.Next() {
		var order LatestOrder
		var expectedStart, expectedEnd, createdAt time.Time
		if err := rows.Scan(
			&order.ID, &order.OrderNo, &order.Status, &order.FulfillmentMode, &order.TimeMode,
			&expectedStart, &expectedEnd, &createdAt, &order.TotalAmountCents,
			&order.MerchantID, &order.MerchantName, &order.StoreName,
			&order.FirstProductName, &order.TotalQty, &order.ItemCount,
		); err != nil {
			return nil, err
		}
		order.ExpectedStartAt = expectedStart.Format(clockLayout)
		order.ExpectedEndAt = expectedEnd.Format(clockLayout)
		order.CreatedAt = createdAt.Format(clockLayout)
		orders = append(orders, order)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return orders, nil
}

func (s *Service) countQuery(ctx context.Context, query string, args ...any) (int64, error) {
	db := txctx.From(ctx, s.db.DB)
	var count int64
	err := db.QueryRowContext(ctx, query, args...).Scan(&count)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return count, nil
}

func changePercent(current, previous int64) float64 {
	if previous == 0 {
		return 0
	}
	value := float64(current-previous) / float64(previous) * 100
	return math.Round(value*10) / 10
}
