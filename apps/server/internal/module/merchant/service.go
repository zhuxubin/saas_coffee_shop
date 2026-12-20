package merchant

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"doppio/server/internal/apperr"
	"doppio/server/internal/database"
	"doppio/server/internal/module/account"
	"doppio/server/internal/module/shared/statscache"
	"doppio/server/internal/txctx"

	"github.com/zeromicro/go-zero/core/stores/redis"
)

const (
	StatusPending  = "pending"
	StatusActive   = "active"
	StatusDisabled = "disabled"
)

type OwnerCreator interface {
	CreateMerchantOwner(ctx context.Context, in account.CreateOwnerInput) (uint64, error)
}

type CategoryEnsurer interface {
	EnsureDefaultCategories(ctx context.Context, merchantID, storeID uint64) error
}

type Service struct {
	db         *database.DB
	owners     OwnerCreator
	categories CategoryEnsurer
	rds        *redis.Redis
}

func NewService(db *database.DB, owners OwnerCreator, categories CategoryEnsurer, rds *redis.Redis) *Service {
	return &Service{db: db, owners: owners, categories: categories, rds: rds}
}

type CreateMerchantInput struct {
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

type CreateMerchantResult struct {
	ID            uint64
	StoreID       uint64
	OwnerUserID   uint64
	OwnerUsername string
	Status        string
}

// CreateMerchant 创建待审核商家，并在同一事务中创建负责人账号、门店与默认分类。
func (s *Service) CreateMerchant(ctx context.Context, in CreateMerchantInput) (*CreateMerchantResult, error) {
	if err := normalizeAndValidateCreate(&in); err != nil {
		return nil, err
	}

	result := &CreateMerchantResult{
		OwnerUsername: in.OwnerUsername,
		Status:        StatusPending,
	}

	err := s.db.Transact(ctx, func(txCtx context.Context) error {
		db := txctx.From(txCtx, s.db.DB)

		res, err := db.ExecContext(txCtx,
			`INSERT INTO merchants (name, contact_name, contact_phone, status) VALUES (?, ?, ?, ?)`,
			in.Name, in.ContactName, in.ContactPhone, StatusPending)
		if err != nil {
			return err
		}
		merchantID, err := res.LastInsertId()
		if err != nil {
			return err
		}
		result.ID = uint64(merchantID)

		ownerID, err := s.owners.CreateMerchantOwner(txCtx, account.CreateOwnerInput{
			MerchantID: result.ID,
			Username:   in.OwnerUsername,
			Password:   in.OwnerPassword,
			Name:       in.ContactName,
			Phone:      in.ContactPhone,
		})
		if err != nil {
			return err
		}
		result.OwnerUserID = ownerID

		res, err = db.ExecContext(txCtx,
			`INSERT INTO stores (merchant_id, name, address, open_time, close_time, delivery_fee_cents, rating, latitude, longitude)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			result.ID, in.StoreName, in.StoreAddress, in.OpenTime, in.CloseTime,
			in.DeliveryFeeCents, nullableFloat(in.Rating), nullableFloat(in.Latitude), nullableFloat(in.Longitude))
		if err != nil {
			return err
		}
		storeID, err := res.LastInsertId()
		if err != nil {
			return err
		}
		result.StoreID = uint64(storeID)

		return s.categories.EnsureDefaultCategories(txCtx, result.ID, result.StoreID)
	})
	if err != nil {
		return nil, err
	}
	statscache.Invalidate(ctx, s.rds, result.ID, time.Now())
	return result, nil
}

type ListInput struct {
	Status   string
	Keyword  string
	Page     int
	PageSize int
}

type ListItem struct {
	ID               uint64
	Name             string
	Status           string
	ContactName      string
	ContactPhone     string
	StoreID          *uint64
	StoreName        string
	StoreAddress     string
	OnSaleCount      int64
	OpenTime         string
	CloseTime        string
	DeliveryFeeCents int64
	Rating           *float64
	CreatedAt        time.Time
}

// ListMerchants 按状态、关键字与分页查询商家列表（含首个门店与在售商品数）。
func (s *Service) ListMerchants(ctx context.Context, in ListInput) ([]ListItem, int64, error) {
	in.Keyword = strings.TrimSpace(in.Keyword)
	if in.Status != "" && in.Status != StatusPending && in.Status != StatusActive && in.Status != StatusDisabled {
		return nil, 0, apperr.Invalid("商家状态筛选无效")
	}

	const fromClause = `
FROM merchants m
LEFT JOIN stores s ON s.id = (
	SELECT st.id FROM stores st WHERE st.merchant_id = m.id AND st.deleted_at IS NULL ORDER BY st.id LIMIT 1
)
WHERE m.deleted_at IS NULL`

	var conditions []string
	var args []any
	if in.Status != "" {
		conditions = append(conditions, "m.status = ?")
		args = append(args, in.Status)
	}
	if in.Keyword != "" {
		like := "%" + in.Keyword + "%"
		conditions = append(conditions, "(m.name LIKE ? OR m.contact_name LIKE ? OR s.name LIKE ?)")
		args = append(args, like, like, like)
	}
	whereClause := fromClause
	if len(conditions) > 0 {
		whereClause += " AND " + strings.Join(conditions, " AND ")
	}

	db := txctx.From(ctx, s.db.DB)

	var total int64
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) "+whereClause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	listQuery := fmt.Sprintf(`
SELECT
	m.id, m.name, m.status, m.contact_name, m.contact_phone, m.created_at,
	s.id, s.name, s.address, s.open_time, s.close_time, s.delivery_fee_cents, s.rating,
	(SELECT COUNT(*) FROM products p WHERE p.store_id = s.id AND p.status = 'on_sale' AND p.deleted_at IS NULL)
%s
ORDER BY m.created_at DESC, m.id DESC
LIMIT ? OFFSET ?`, whereClause)

	listArgs := append(append([]any{}, args...), in.PageSize, (in.Page-1)*in.PageSize)
	rows, err := db.QueryContext(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]ListItem, 0)
	for rows.Next() {
		var item ListItem
		var storeID sql.NullInt64
		var storeName, storeAddress, openTime, closeTime sql.NullString
		var fee sql.NullInt64
		var rating sql.NullFloat64

		if err := rows.Scan(
			&item.ID, &item.Name, &item.Status, &item.ContactName, &item.ContactPhone, &item.CreatedAt,
			&storeID, &storeName, &storeAddress, &openTime, &closeTime, &fee, &rating,
			&item.OnSaleCount,
		); err != nil {
			return nil, 0, err
		}

		if storeID.Valid {
			v := uint64(storeID.Int64)
			item.StoreID = &v
		}
		item.StoreName = storeName.String
		item.StoreAddress = storeAddress.String
		item.OpenTime = formatClock(openTime.String)
		item.CloseTime = formatClock(closeTime.String)
		if fee.Valid {
			item.DeliveryFeeCents = fee.Int64
		}
		if rating.Valid {
			v := rating.Float64
			item.Rating = &v
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func normalizeAndValidateCreate(in *CreateMerchantInput) error {
	in.Name = strings.TrimSpace(in.Name)
	in.ContactName = strings.TrimSpace(in.ContactName)
	in.ContactPhone = strings.TrimSpace(in.ContactPhone)
	in.OwnerUsername = strings.TrimSpace(in.OwnerUsername)
	in.StoreName = strings.TrimSpace(in.StoreName)
	in.StoreAddress = strings.TrimSpace(in.StoreAddress)
	in.OpenTime = strings.TrimSpace(in.OpenTime)
	in.CloseTime = strings.TrimSpace(in.CloseTime)

	if in.Name == "" || utf8.RuneCountInString(in.Name) > 32 {
		return apperr.Invalid("商家名称不能为空且不超过 32 个字")
	}
	if in.ContactName == "" || utf8.RuneCountInString(in.ContactName) > 32 {
		return apperr.Invalid("负责人姓名不能为空且不超过 32 个字")
	}
	if utf8.RuneCountInString(in.ContactPhone) > 20 {
		return apperr.Invalid("联系电话不超过 20 个字符")
	}
	if in.OwnerUsername == "" {
		return apperr.Invalid("请输入负责人登录账号")
	}
	if len(in.OwnerPassword) < 6 || len(in.OwnerPassword) > 64 {
		return apperr.Invalid("初始密码长度需为 6-64 位")
	}
	if in.StoreName == "" || utf8.RuneCountInString(in.StoreName) > 32 {
		return apperr.Invalid("门店名称不能为空且不超过 32 个字")
	}
	if in.StoreAddress == "" || utf8.RuneCountInString(in.StoreAddress) > 64 {
		return apperr.Invalid("店铺地址不能为空且不超过 64 个字")
	}
	open, close, err := validateHours(in.OpenTime, in.CloseTime)
	if err != nil {
		return err
	}
	in.OpenTime, in.CloseTime = open, close

	if in.DeliveryFeeCents < 0 {
		return apperr.Invalid("每单配送费不能为负数")
	}
	if in.Rating != nil && (*in.Rating < 0 || *in.Rating > 5) {
		return apperr.Invalid("评分需在 0-5 之间")
	}
	if in.Latitude != nil && (*in.Latitude < -90 || *in.Latitude > 90) {
		return apperr.Invalid("纬度需在 -90 到 90 之间")
	}
	if in.Longitude != nil && (*in.Longitude < -180 || *in.Longitude > 180) {
		return apperr.Invalid("经度需在 -180 到 180 之间")
	}
	return nil
}

const (
	ActionApprove = "approve"
	ActionReject  = "reject"
	ActionDisable = "disable"
	ActionEnable  = "enable"
)

type StatusActionResult struct {
	ID     uint64
	Status string
}

var statusTransitions = map[string]struct {
	from string
	to   string
}{
	ActionApprove: {from: StatusPending, to: StatusActive},
	ActionReject:  {from: StatusPending, to: StatusDisabled},
	ActionDisable: {from: StatusActive, to: StatusDisabled},
	ActionEnable:  {from: StatusDisabled, to: StatusActive},
}

// ChangeStatus 执行商家审核状态流转，使用带当前状态条件的更新防止非法或重复操作。
func (s *Service) ChangeStatus(ctx context.Context, merchantID uint64, action string, operatorAdminID uint64) (*StatusActionResult, error) {
	transition, ok := statusTransitions[action]
	if !ok {
		return nil, apperr.Invalid("无效的操作")
	}

	db := txctx.From(ctx, s.db.DB)
	res, err := db.ExecContext(ctx,
		`UPDATE merchants SET status = ?, reviewed_by = ?, reviewed_at = NOW()
		 WHERE id = ? AND status = ? AND deleted_at IS NULL`,
		transition.to, operatorAdminID, merchantID, transition.from)
	if err != nil {
		return nil, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if affected == 0 {
		var current string
		err := db.QueryRowContext(ctx,
			`SELECT status FROM merchants WHERE id = ? AND deleted_at IS NULL`, merchantID).Scan(&current)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.NotFound("商家不存在")
		}
		if err != nil {
			return nil, err
		}
		return nil, apperr.Conflict("当前商家状态不允许该操作")
	}
	statscache.Invalidate(ctx, s.rds, merchantID, time.Now())
	return &StatusActionResult{ID: merchantID, Status: transition.to}, nil
}

type StoreSettings struct {
	MerchantID       uint64
	MerchantName     string
	MerchantStatus   string
	ContactName      string
	StoreID          uint64
	StoreName        string
	Address          string
	OpenTime         string
	CloseTime        string
	DeliveryFeeCents int64
}

type UpdateStoreInput struct {
	MerchantName     string `json:"merchant_name"`
	StoreName        string `json:"store_name"`
	Address          string `json:"address"`
	OpenTime         string `json:"open_time"`
	CloseTime        string `json:"close_time"`
	DeliveryFeeCents int64  `json:"delivery_fee_cents"`
}

// GetStoreSettings 返回商家负责人可见的商家与门店信息（一期每个商家一个门店）。
func (s *Service) GetStoreSettings(ctx context.Context, merchantID uint64) (*StoreSettings, error) {
	db := txctx.From(ctx, s.db.DB)
	row := db.QueryRowContext(ctx,
		`SELECT m.id, m.name, m.status, m.contact_name, s.id, s.name, s.address, s.open_time, s.close_time, s.delivery_fee_cents
		 FROM merchants m
		 JOIN stores s ON s.merchant_id = m.id AND s.deleted_at IS NULL
		 WHERE m.id = ? AND m.deleted_at IS NULL
		 ORDER BY s.id LIMIT 1`, merchantID)
	settings, err := scanStoreSettings(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.NotFound("门店不存在")
	}
	if err != nil {
		return nil, err
	}
	return settings, nil
}

// UpdateStoreSettings 修改商家名称与门店名称、地址、营业时间、每单配送费。
func (s *Service) UpdateStoreSettings(ctx context.Context, merchantID uint64, in UpdateStoreInput) (*StoreSettings, error) {
	in.MerchantName = strings.TrimSpace(in.MerchantName)
	in.StoreName = strings.TrimSpace(in.StoreName)
	in.Address = strings.TrimSpace(in.Address)
	in.OpenTime = strings.TrimSpace(in.OpenTime)
	in.CloseTime = strings.TrimSpace(in.CloseTime)

	if in.MerchantName == "" || utf8.RuneCountInString(in.MerchantName) > 32 {
		return nil, apperr.Invalid("商家名称不能为空且不超过 32 个字")
	}
	if in.StoreName == "" || utf8.RuneCountInString(in.StoreName) > 32 {
		return nil, apperr.Invalid("门店名称不能为空且不超过 32 个字")
	}
	if in.Address == "" || utf8.RuneCountInString(in.Address) > 64 {
		return nil, apperr.Invalid("店铺地址不能为空且不超过 64 个字")
	}
	open, close, err := validateHours(in.OpenTime, in.CloseTime)
	if err != nil {
		return nil, err
	}
	in.OpenTime, in.CloseTime = open, close
	if in.DeliveryFeeCents < 0 {
		return nil, apperr.Invalid("每单配送费不能为负数")
	}

	err = s.db.Transact(ctx, func(txCtx context.Context) error {
		db := txctx.From(txCtx, s.db.DB)
		var storeID uint64
		err := db.QueryRowContext(txCtx,
			`SELECT s.id FROM stores s
			 JOIN merchants m ON m.id = s.merchant_id AND m.deleted_at IS NULL
			 WHERE s.merchant_id = ? AND s.deleted_at IS NULL
			 ORDER BY s.id LIMIT 1`, merchantID).Scan(&storeID)
		if errors.Is(err, sql.ErrNoRows) {
			return apperr.NotFound("门店不存在")
		}
		if err != nil {
			return err
		}

		if _, err := db.ExecContext(txCtx,
			`UPDATE merchants SET name = ? WHERE id = ? AND deleted_at IS NULL`,
			in.MerchantName, merchantID); err != nil {
			return err
		}
		if _, err := db.ExecContext(txCtx,
			`UPDATE stores SET name = ?, address = ?, open_time = ?, close_time = ?, delivery_fee_cents = ?
			 WHERE id = ? AND merchant_id = ? AND deleted_at IS NULL`,
			in.StoreName, in.Address, in.OpenTime, in.CloseTime, in.DeliveryFeeCents, storeID, merchantID); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	statscache.Invalidate(ctx, s.rds, merchantID, time.Now())
	return s.GetStoreSettings(ctx, merchantID)
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanStoreSettings(row rowScanner) (*StoreSettings, error) {
	var settings StoreSettings
	var openTime, closeTime string
	if err := row.Scan(
		&settings.MerchantID, &settings.MerchantName, &settings.MerchantStatus, &settings.ContactName,
		&settings.StoreID, &settings.StoreName, &settings.Address, &openTime, &closeTime, &settings.DeliveryFeeCents,
	); err != nil {
		return nil, err
	}
	settings.OpenTime = formatClock(openTime)
	settings.CloseTime = formatClock(closeTime)
	return &settings, nil
}

type PublicStore struct {
	StoreID          uint64
	MerchantID       uint64
	MerchantName     string
	StoreName        string
	Address          string
	Rating           *float64
	DeliveryFeeCents int64
	OpenTime         string
	CloseTime        string
	Latitude         *float64
	Longitude        *float64
	DistanceMeters   *int64
	CoverImageURL    string
}

// ListPublicStores 面向顾客的门店列表：仅营业中商家的门店；提供经纬度时计算距离并按距离升序。
func (s *Service) ListPublicStores(ctx context.Context, lat, lng *float64) ([]PublicStore, error) {
	db := txctx.From(ctx, s.db.DB)
	rows, err := db.QueryContext(ctx,
		`SELECT s.id, m.id, m.name, s.name, s.address, s.rating, s.delivery_fee_cents,
		        s.open_time, s.close_time, s.latitude, s.longitude,
		        COALESCE((
		            SELECT p.image_url FROM products p
		            WHERE p.store_id = s.id AND p.deleted_at IS NULL AND p.status = 'on_sale'
		            ORDER BY p.sort_order ASC, p.id ASC LIMIT 1
		        ), '')
		 FROM stores s
		 JOIN merchants m ON m.id = s.merchant_id AND m.deleted_at IS NULL AND m.status = ?
		 WHERE s.deleted_at IS NULL
		 ORDER BY s.sort_order ASC, s.id ASC`, StatusActive)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stores := make([]PublicStore, 0)
	for rows.Next() {
		var store PublicStore
		var rating, storeLat, storeLng sql.NullFloat64
		var openTime, closeTime string
		if err := rows.Scan(
			&store.StoreID, &store.MerchantID, &store.MerchantName, &store.StoreName, &store.Address,
			&rating, &store.DeliveryFeeCents, &openTime, &closeTime, &storeLat, &storeLng,
			&store.CoverImageURL,
		); err != nil {
			return nil, err
		}
		if rating.Valid {
			v := rating.Float64
			store.Rating = &v
		}
		if storeLat.Valid {
			v := storeLat.Float64
			store.Latitude = &v
		}
		if storeLng.Valid {
			v := storeLng.Float64
			store.Longitude = &v
		}
		store.OpenTime = formatClock(openTime)
		store.CloseTime = formatClock(closeTime)
		stores = append(stores, store)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if lat != nil && lng != nil {
		for i := range stores {
			if stores[i].Latitude != nil && stores[i].Longitude != nil {
				d := int64(math.Round(haversineMeters(*lat, *lng, *stores[i].Latitude, *stores[i].Longitude)))
				stores[i].DistanceMeters = &d
			}
		}
		sort.SliceStable(stores, func(i, j int) bool {
			di, dj := stores[i].DistanceMeters, stores[j].DistanceMeters
			if di == nil {
				return false
			}
			if dj == nil {
				return true
			}
			return *di < *dj
		})
	}
	return stores, nil
}

type StoreForOrdering struct {
	StoreID          uint64
	MerchantID       uint64
	MerchantName     string
	MerchantStatus   string
	StoreName        string
	Address          string
	OpenTime         string
	CloseTime        string
	DeliveryFeeCents int64
}

// GetStoreForOrdering 返回下单与时段计算所需的门店及商家信息；商家状态由调用方决定如何拒绝。
func (s *Service) GetStoreForOrdering(ctx context.Context, storeID uint64) (*StoreForOrdering, error) {
	db := txctx.From(ctx, s.db.DB)
	var info StoreForOrdering
	var openTime, closeTime string
	err := db.QueryRowContext(ctx,
		`SELECT s.id, s.merchant_id, m.name, m.status, s.name, s.address, s.open_time, s.close_time, s.delivery_fee_cents
		 FROM stores s
		 JOIN merchants m ON m.id = s.merchant_id AND m.deleted_at IS NULL
		 WHERE s.id = ? AND s.deleted_at IS NULL`, storeID).
		Scan(&info.StoreID, &info.MerchantID, &info.MerchantName, &info.MerchantStatus,
			&info.StoreName, &info.Address, &openTime, &closeTime, &info.DeliveryFeeCents)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.NotFound("门店不存在")
	}
	if err != nil {
		return nil, err
	}
	info.OpenTime = formatClock(openTime)
	info.CloseTime = formatClock(closeTime)
	return &info, nil
}

// SearchMerchantIDs 按商家名称模糊搜索匹配的商家 ID，供平台订单按商家搜索。
func (s *Service) SearchMerchantIDs(ctx context.Context, keyword string) ([]uint64, error) {
	keyword = strings.TrimSpace(keyword)
	if keyword == "" {
		return []uint64{}, nil
	}
	db := txctx.From(ctx, s.db.DB)
	like := "%" + keyword + "%"
	rows, err := db.QueryContext(ctx,
		`SELECT id FROM merchants WHERE name LIKE ? AND deleted_at IS NULL ORDER BY id DESC LIMIT 100`, like)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := make([]uint64, 0)
	for rows.Next() {
		var id uint64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return ids, nil
}

func haversineMeters(lat1, lng1, lat2, lng2 float64) float64 {
	const earthRadiusMeters = 6371000.0
	rad := math.Pi / 180
	dLat := (lat2 - lat1) * rad
	dLng := (lng2 - lng1) * rad
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*rad)*math.Cos(lat2*rad)*math.Sin(dLng/2)*math.Sin(dLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return earthRadiusMeters * c
}

func validateHours(openRaw, closeRaw string) (string, string, error) {
	openTime, err := time.Parse("15:04", openRaw)
	if err != nil || len(openRaw) != 5 || openTime.Format("15:04") != openRaw {
		return "", "", apperr.Invalid("营业开始时间格式应为 HH:MM")
	}
	closeTime, err := time.Parse("15:04", closeRaw)
	if err != nil || len(closeRaw) != 5 || closeTime.Format("15:04") != closeRaw {
		return "", "", apperr.Invalid("营业结束时间格式应为 HH:MM")
	}
	openMinutes := openTime.Hour()*60 + openTime.Minute()
	closeMinutes := closeTime.Hour()*60 + closeTime.Minute()
	if closeMinutes <= openMinutes {
		return "", "", apperr.Invalid("营业结束时间需晚于开始时间")
	}
	if closeMinutes-openMinutes < 60 {
		return "", "", apperr.Invalid("营业时间至少为一小时")
	}
	return openTime.Format("15:04"), closeTime.Format("15:04"), nil
}

func nullableFloat(v *float64) any {
	if v == nil {
		return nil
	}
	return *v
}

// formatClock 把 MySQL TIME 的 HH:MM:SS 转为 HH:MM。
func formatClock(s string) string {
	if len(s) >= 5 {
		return s[:5]
	}
	return s
}
