package catalog

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"doppio/server/internal/apperr"
	"doppio/server/internal/database"
	"doppio/server/internal/module/shared/statscache"
	"doppio/server/internal/txctx"

	"github.com/zeromicro/go-zero/core/stores/redis"
)

// DefaultCategoryNames 是新门店初始化的默认分类。
var DefaultCategoryNames = []string{"拿铁", "美式", "特调"}

const (
	ProductStatusOnSale   = "on_sale"
	ProductStatusOffShelf = "off_shelf"

	maxUploadBytes = 2 << 20
)

var (
	uploadNamePattern = regexp.MustCompile(`^[a-f0-9]{32}\.(png|jpg|webp|gif)$`)
	seedAssetPattern  = regexp.MustCompile(`^[a-z0-9-]{1,64}\.(png|jpg|webp|gif)$`)
	allowedImageTypes = map[string]string{
		"image/png":  ".png",
		"image/jpeg": ".jpg",
		"image/webp": ".webp",
		"image/gif":  ".gif",
	}
)

type Service struct {
	db        *database.DB
	uploadDir string
	assetDir  string
	rds       *redis.Redis
}

func NewService(db *database.DB, uploadDir, assetDir string, rds *redis.Redis) *Service {
	if strings.TrimSpace(uploadDir) == "" {
		uploadDir = "data/uploads"
	}
	if strings.TrimSpace(assetDir) == "" {
		assetDir = "assets/products"
	}
	return &Service{db: db, uploadDir: uploadDir, assetDir: assetDir, rds: rds}
}

func (s *Service) invalidateStats(merchantID uint64) {
	statscache.Invalidate(context.Background(), s.rds, merchantID, time.Now())
}

// EnsureDefaultCategories 为新门店创建默认分类（幂等）。
func (s *Service) EnsureDefaultCategories(ctx context.Context, merchantID, storeID uint64) error {
	db := txctx.From(ctx, s.db.DB)
	for i, name := range DefaultCategoryNames {
		if _, err := db.ExecContext(ctx,
			`INSERT INTO categories (merchant_id, store_id, name, sort_order)
			 VALUES (?, ?, ?, ?)
			 ON DUPLICATE KEY UPDATE sort_order = VALUES(sort_order)`,
			merchantID, storeID, name, i+1); err != nil {
			return err
		}
	}
	return nil
}

type Category struct {
	ID        uint64
	Name      string
	SortOrder int
}

func (s *Service) ListCategories(ctx context.Context, merchantID uint64) ([]Category, error) {
	db := txctx.From(ctx, s.db.DB)
	storeID, err := s.storeIDForMerchant(ctx, merchantID)
	if err != nil {
		return nil, err
	}
	rows, err := db.QueryContext(ctx,
		`SELECT id, name, sort_order FROM categories
		 WHERE merchant_id = ? AND store_id = ?
		 ORDER BY sort_order ASC, id ASC`, merchantID, storeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := make([]Category, 0)
	for rows.Next() {
		var category Category
		if err := rows.Scan(&category.ID, &category.Name, &category.SortOrder); err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return categories, nil
}

type Product struct {
	ID              uint64
	Name            string
	FlavorNote      string
	CategoryID      uint64
	CategoryName    string
	BasePriceCents  int64
	ImageURL        string
	TemperatureType string
	Status          string
	Sold7d          int64
}

type ProductInput struct {
	Name            string `json:"name"`
	FlavorNote      string `json:"flavor_note"`
	CategoryID      uint64 `json:"category_id"`
	BasePriceCents  int64  `json:"base_price_cents"`
	ImageURL        string `json:"image_url"`
	TemperatureType string `json:"temperature_type"`
}

type ListProductsInput struct {
	Status   string
	Keyword  string
	Page     int
	PageSize int
}

// ListProducts 分页查询当前商家的商品，附带分类名与近 7 日销量（有效订单按杯数汇总）。
func (s *Service) ListProducts(ctx context.Context, merchantID uint64, in ListProductsInput) ([]Product, int64, error) {
	if in.Status != "" && in.Status != ProductStatusOnSale && in.Status != ProductStatusOffShelf {
		return nil, 0, apperr.Invalid("商品状态筛选无效")
	}
	storeID, err := s.storeIDForMerchant(ctx, merchantID)
	if err != nil {
		return nil, 0, err
	}

	const fromClause = `
FROM products p
JOIN categories c ON c.id = p.category_id
WHERE p.merchant_id = ? AND p.store_id = ? AND p.deleted_at IS NULL`

	args := []any{merchantID, storeID}
	whereClause := fromClause
	if in.Status != "" {
		whereClause += " AND p.status = ?"
		args = append(args, in.Status)
	}
	if kw := strings.TrimSpace(in.Keyword); kw != "" {
		whereClause += " AND p.name LIKE ?"
		args = append(args, "%"+kw+"%")
	}

	db := txctx.From(ctx, s.db.DB)
	var total int64
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) "+whereClause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	listQuery := fmt.Sprintf(`
SELECT p.id, p.name, p.flavor_note, p.category_id, c.name, p.base_price_cents, p.image_url, p.temperature_type, p.status,
       (SELECT COALESCE(SUM(oi.qty), 0)
        FROM order_items oi
        JOIN orders o ON o.id = oi.order_id
        WHERE oi.product_id = p.id AND o.store_id = p.store_id
          AND o.status <> 'cancelled'
          AND o.created_at >= DATE_SUB(NOW(), INTERVAL 7 DAY)) AS sold_7d
%s
ORDER BY p.id DESC
LIMIT ? OFFSET ?`, whereClause)

	listArgs := append(append([]any{}, args...), in.PageSize, (in.Page-1)*in.PageSize)
	rows, err := db.QueryContext(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	products := make([]Product, 0)
	for rows.Next() {
		var product Product
		if err := rows.Scan(
			&product.ID, &product.Name, &product.FlavorNote, &product.CategoryID, &product.CategoryName,
			&product.BasePriceCents, &product.ImageURL, &product.TemperatureType, &product.Status, &product.Sold7d,
		); err != nil {
			return nil, 0, err
		}
		products = append(products, product)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return products, total, nil
}

// CreateProduct 创建在售商品并自动绑定平台内置的全部规格组。
func (s *Service) CreateProduct(ctx context.Context, merchantID uint64, in ProductInput) (*Product, error) {
	if err := normalizeAndValidateProduct(&in); err != nil {
		return nil, err
	}
	storeID, err := s.storeIDForMerchant(ctx, merchantID)
	if err != nil {
		return nil, err
	}
	if err := s.ensureCategoryInStore(ctx, merchantID, storeID, in.CategoryID); err != nil {
		return nil, err
	}

	var productID uint64
	err = s.db.Transact(ctx, func(txCtx context.Context) error {
		db := txctx.From(txCtx, s.db.DB)
		res, err := db.ExecContext(txCtx,
			`INSERT INTO products (merchant_id, store_id, category_id, name, flavor_note, base_price_cents, image_url, temperature_type, status)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			merchantID, storeID, in.CategoryID, in.Name, in.FlavorNote, in.BasePriceCents, in.ImageURL, in.TemperatureType, ProductStatusOnSale)
		if err != nil {
			return err
		}
		lastID, err := res.LastInsertId()
		if err != nil {
			return err
		}
		productID = uint64(lastID)
		_, err = db.ExecContext(txCtx,
			`INSERT INTO product_spec_groups (product_id, group_id, sort_order)
			 SELECT ?, id, sort_order FROM spec_groups
			 ON DUPLICATE KEY UPDATE sort_order = VALUES(sort_order)`,
			productID)
		return err
	})
	if err != nil {
		return nil, err
	}
	s.invalidateStats(merchantID)
	return s.findProduct(ctx, merchantID, productID)
}

// UpdateProduct 修改当前商家的商品基础信息。
func (s *Service) UpdateProduct(ctx context.Context, merchantID, productID uint64, in ProductInput) (*Product, error) {
	if err := normalizeAndValidateProduct(&in); err != nil {
		return nil, err
	}
	storeID, err := s.storeIDForMerchant(ctx, merchantID)
	if err != nil {
		return nil, err
	}
	if err := s.ensureProductExists(ctx, merchantID, productID); err != nil {
		return nil, err
	}
	if err := s.ensureCategoryInStore(ctx, merchantID, storeID, in.CategoryID); err != nil {
		return nil, err
	}

	db := txctx.From(ctx, s.db.DB)
	if _, err := db.ExecContext(ctx,
		`UPDATE products
		 SET name = ?, flavor_note = ?, category_id = ?, base_price_cents = ?, image_url = ?, temperature_type = ?
		 WHERE id = ? AND merchant_id = ? AND deleted_at IS NULL`,
		in.Name, in.FlavorNote, in.CategoryID, in.BasePriceCents, in.ImageURL, in.TemperatureType,
		productID, merchantID); err != nil {
		return nil, err
	}
	s.invalidateStats(merchantID)
	return s.findProduct(ctx, merchantID, productID)
}

// UpdateProductStatus 上架或下架商品。
func (s *Service) UpdateProductStatus(ctx context.Context, merchantID, productID uint64, status string) (*Product, error) {
	if status != ProductStatusOnSale && status != ProductStatusOffShelf {
		return nil, apperr.Invalid("商品状态无效")
	}
	if err := s.ensureProductExists(ctx, merchantID, productID); err != nil {
		return nil, err
	}
	db := txctx.From(ctx, s.db.DB)
	if _, err := db.ExecContext(ctx,
		`UPDATE products SET status = ? WHERE id = ? AND merchant_id = ? AND deleted_at IS NULL`,
		status, productID, merchantID); err != nil {
		return nil, err
	}
	s.invalidateStats(merchantID)
	return s.findProduct(ctx, merchantID, productID)
}

type PublicMenu struct {
	StoreID    uint64
	Categories []Category
	Products   []Product
}

// ListPublicMenu 返回顾客端可见的门店菜单：门店所属商家须为营业中，商品仅包含在售状态。
func (s *Service) ListPublicMenu(ctx context.Context, storeID uint64) (*PublicMenu, error) {
	db := txctx.From(ctx, s.db.DB)
	var merchantID uint64
	err := db.QueryRowContext(ctx,
		`SELECT s.merchant_id
		 FROM stores s
		 JOIN merchants m ON m.id = s.merchant_id AND m.deleted_at IS NULL AND m.status = 'active'
		 WHERE s.id = ? AND s.deleted_at IS NULL`, storeID).Scan(&merchantID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.NotFound("门店不存在或未营业")
	}
	if err != nil {
		return nil, err
	}

	catRows, err := db.QueryContext(ctx,
		`SELECT id, name, sort_order FROM categories
		 WHERE merchant_id = ? AND store_id = ?
		 ORDER BY sort_order ASC, id ASC`, merchantID, storeID)
	if err != nil {
		return nil, err
	}
	defer catRows.Close()
	categories := make([]Category, 0)
	for catRows.Next() {
		var category Category
		if err := catRows.Scan(&category.ID, &category.Name, &category.SortOrder); err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}
	if err := catRows.Err(); err != nil {
		return nil, err
	}

	rows, err := db.QueryContext(ctx,
		`SELECT p.id, p.name, p.flavor_note, p.category_id, c.name, p.base_price_cents, p.image_url, p.temperature_type, p.status
		 FROM products p
		 JOIN categories c ON c.id = p.category_id
		 WHERE p.merchant_id = ? AND p.store_id = ? AND p.deleted_at IS NULL AND p.status = ?
		 ORDER BY p.id ASC`, merchantID, storeID, ProductStatusOnSale)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	products := make([]Product, 0)
	for rows.Next() {
		var product Product
		if err := rows.Scan(
			&product.ID, &product.Name, &product.FlavorNote, &product.CategoryID, &product.CategoryName,
			&product.BasePriceCents, &product.ImageURL, &product.TemperatureType, &product.Status,
		); err != nil {
			return nil, err
		}
		products = append(products, product)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &PublicMenu{StoreID: storeID, Categories: categories, Products: products}, nil
}

type SpecOption struct {
	ID                    uint64
	Name                  string
	SpecLabel             string
	PriceDeltaCents       int64
	ApplicableTemperature string
}

type SpecGroup struct {
	ID         uint64
	Code       string
	Name       string
	SelectType string
	Required   bool
	Options    []SpecOption
}

type PublicProduct struct {
	ID              uint64
	MerchantID      uint64
	StoreID         uint64
	MerchantName    string
	StoreName       string
	CategoryID      uint64
	CategoryName    string
	Name            string
	FlavorNote      string
	BasePriceCents  int64
	ImageURL        string
	TemperatureType string
	Status          string
	SpecGroups      []SpecGroup
}

// GetPublicProduct 返回顾客端商品详情与适用的规格选项。
// 门店所属商家须为营业中；温度组选项按商品冷热属性过滤；已下架商品仍返回详情与状态用于提示。
func (s *Service) GetPublicProduct(ctx context.Context, productID uint64) (*PublicProduct, error) {
	db := txctx.From(ctx, s.db.DB)
	var product PublicProduct
	err := db.QueryRowContext(ctx,
		`SELECT p.id, p.merchant_id, p.store_id, m.name, s.name, p.category_id, c.name, p.name, p.flavor_note,
		        p.base_price_cents, p.image_url, p.temperature_type, p.status
		 FROM products p
		 JOIN categories c ON c.id = p.category_id
		 JOIN stores s ON s.id = p.store_id AND s.deleted_at IS NULL
		 JOIN merchants m ON m.id = p.merchant_id AND m.deleted_at IS NULL AND m.status = 'active'
		 WHERE p.id = ? AND p.deleted_at IS NULL`, productID).Scan(
		&product.ID, &product.MerchantID, &product.StoreID, &product.MerchantName, &product.StoreName,
		&product.CategoryID, &product.CategoryName, &product.Name, &product.FlavorNote,
		&product.BasePriceCents, &product.ImageURL, &product.TemperatureType, &product.Status,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.NotFound("商品不存在或门店未营业")
	}
	if err != nil {
		return nil, err
	}

	groups, err := s.loadSpecGroups(ctx, productID, product.TemperatureType)
	if err != nil {
		return nil, err
	}
	product.SpecGroups = groups
	return &product, nil
}

// loadSpecGroups 读取商品绑定的规格组与启用选项；temperatureFilter 非空时按商品冷热属性过滤温度选项。
func (s *Service) loadSpecGroups(ctx context.Context, productID uint64, temperatureFilter string) ([]SpecGroup, error) {
	db := txctx.From(ctx, s.db.DB)
	groupRows, err := db.QueryContext(ctx,
		`SELECT g.id, g.code, g.name, g.select_type, g.required
		 FROM product_spec_groups psg
		 JOIN spec_groups g ON g.id = psg.group_id
		 WHERE psg.product_id = ?
		 ORDER BY psg.sort_order ASC, g.sort_order ASC, g.id ASC`, productID)
	if err != nil {
		return nil, err
	}
	groups := make([]SpecGroup, 0)
	groupIndex := make(map[uint64]int)
	for groupRows.Next() {
		var group SpecGroup
		if err := groupRows.Scan(&group.ID, &group.Code, &group.Name, &group.SelectType, &group.Required); err != nil {
			groupRows.Close()
			return nil, err
		}
		group.Options = make([]SpecOption, 0)
		groupIndex[group.ID] = len(groups)
		groups = append(groups, group)
	}
	if err := groupRows.Err(); err != nil {
		groupRows.Close()
		return nil, err
	}
	groupRows.Close()

	if len(groups) > 0 {
		placeholders := make([]string, 0, len(groups))
		args := make([]any, 0, len(groups))
		for _, group := range groups {
			placeholders = append(placeholders, "?")
			args = append(args, group.ID)
		}
		optionRows, err := db.QueryContext(ctx, fmt.Sprintf(
			`SELECT group_id, id, name, spec_label, price_delta_cents, applicable_temperature
			 FROM spec_options
			 WHERE status = 'active' AND group_id IN (%s)
			 ORDER BY sort_order ASC, id ASC`, strings.Join(placeholders, ",")), args...)
		if err != nil {
			return nil, err
		}
		for optionRows.Next() {
			var groupID uint64
			var option SpecOption
			if err := optionRows.Scan(
				&groupID, &option.ID, &option.Name, &option.SpecLabel, &option.PriceDeltaCents, &option.ApplicableTemperature,
			); err != nil {
				optionRows.Close()
				return nil, err
			}
			idx, ok := groupIndex[groupID]
			if !ok {
				continue
			}
			if temperatureFilter != "" && !optionAppliesToTemperature(temperatureFilter, option.ApplicableTemperature) {
				continue
			}
			groups[idx].Options = append(groups[idx].Options, option)
		}
		if err := optionRows.Err(); err != nil {
			optionRows.Close()
			return nil, err
		}
		optionRows.Close()
	}

	filtered := make([]SpecGroup, 0, len(groups))
	for _, group := range groups {
		if len(group.Options) > 0 {
			filtered = append(filtered, group)
		}
	}
	return filtered, nil
}

type OrderProduct struct {
	ID              uint64
	MerchantID      uint64
	StoreID         uint64
	Name            string
	ImageURL        string
	BasePriceCents  int64
	TemperatureType string
	Status          string
	SpecGroups      []SpecGroup
}

// GetProductForOrder 返回下单校验所需的商品与全部启用规格选项（不预过滤温度，由下单方校验合法性）。
func (s *Service) GetProductForOrder(ctx context.Context, productID uint64) (*OrderProduct, error) {
	db := txctx.From(ctx, s.db.DB)
	var product OrderProduct
	err := db.QueryRowContext(ctx,
		`SELECT id, merchant_id, store_id, name, image_url, base_price_cents, temperature_type, status
		 FROM products WHERE id = ? AND deleted_at IS NULL`, productID).Scan(
		&product.ID, &product.MerchantID, &product.StoreID, &product.Name, &product.ImageURL,
		&product.BasePriceCents, &product.TemperatureType, &product.Status,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.NotFound("商品不存在，请刷新购物袋")
	}
	if err != nil {
		return nil, err
	}
	groups, err := s.loadSpecGroups(ctx, productID, "")
	if err != nil {
		return nil, err
	}
	product.SpecGroups = groups
	return &product, nil
}

// ResolveProductForFavorite 校验商品可被收藏（所属门店与商家营业中），返回商品归属。
func (s *Service) ResolveProductForFavorite(ctx context.Context, productID uint64) (uint64, uint64, error) {
	db := txctx.From(ctx, s.db.DB)
	var merchantID, storeID uint64
	err := db.QueryRowContext(ctx,
		`SELECT p.merchant_id, p.store_id
		 FROM products p
		 JOIN stores s ON s.id = p.store_id AND s.deleted_at IS NULL
		 JOIN merchants m ON m.id = p.merchant_id AND m.deleted_at IS NULL AND m.status = 'active'
		 WHERE p.id = ? AND p.deleted_at IS NULL`, productID).Scan(&merchantID, &storeID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, 0, apperr.NotFound("商品不存在")
	}
	if err != nil {
		return 0, 0, err
	}
	return merchantID, storeID, nil
}

func optionAppliesToTemperature(productTemp, applicable string) bool {
	if applicable == "any" || productTemp == "both" {
		return true
	}
	return applicable == productTemp
}

type UploadInput struct {
	MerchantID   uint64
	UploaderID   uint64
	OriginalName string
	Data         []byte
}

type UploadResult struct {
	FileID uint64
	URL    string
}

// SaveUpload 校验图片并保存到本地存储目录，同时记录上传文件表。
func (s *Service) SaveUpload(ctx context.Context, in UploadInput) (*UploadResult, error) {
	if len(in.Data) == 0 {
		return nil, apperr.Invalid("请选择要上传的图片")
	}
	if len(in.Data) > maxUploadBytes {
		return nil, apperr.Invalid("图片大小不能超过 2MB")
	}
	mime := http.DetectContentType(in.Data)
	ext, ok := allowedImageTypes[mime]
	if !ok {
		return nil, apperr.Invalid("仅支持 PNG、JPG、WEBP、GIF 图片")
	}
	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		return nil, apperr.Internal("保存图片失败", err)
	}
	filename := hex.EncodeToString(random) + ext

	if err := os.MkdirAll(s.uploadDir, 0o755); err != nil {
		return nil, apperr.Internal("保存图片失败", err)
	}
	if err := os.WriteFile(filepath.Join(s.uploadDir, filename), in.Data, 0o644); err != nil {
		return nil, apperr.Internal("保存图片失败", err)
	}

	db := txctx.From(ctx, s.db.DB)
	res, err := db.ExecContext(ctx,
		`INSERT INTO files (merchant_id, uploader_type, uploader_id, original_name, storage_path, mime_type, size_bytes)
		 VALUES (?, 'merchant', ?, ?, ?, ?, ?)`,
		in.MerchantID, in.UploaderID, in.OriginalName, filename, mime, len(in.Data))
	if err != nil {
		_ = os.Remove(filepath.Join(s.uploadDir, filename))
		return nil, err
	}
	fileID, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return &UploadResult{FileID: uint64(fileID), URL: "/uploads/" + filename}, nil
}

// ResolveUploadPath 返回已上传文件或内置素材的本地路径，文件名不合法时返回错误。
func (s *Service) ResolveUploadPath(name string) (string, error) {
	if uploadNamePattern.MatchString(name) {
		return filepath.Join(s.uploadDir, name), nil
	}
	if seedAssetPattern.MatchString(name) {
		return filepath.Join(s.assetDir, name), nil
	}
	return "", apperr.NotFound("文件不存在")
}

func (s *Service) storeIDForMerchant(ctx context.Context, merchantID uint64) (uint64, error) {
	db := txctx.From(ctx, s.db.DB)
	var storeID uint64
	err := db.QueryRowContext(ctx,
		`SELECT s.id FROM stores s
		 JOIN merchants m ON m.id = s.merchant_id AND m.deleted_at IS NULL
		 WHERE s.merchant_id = ? AND s.deleted_at IS NULL
		 ORDER BY s.id LIMIT 1`, merchantID).Scan(&storeID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, apperr.NotFound("门店不存在")
	}
	if err != nil {
		return 0, err
	}
	return storeID, nil
}

func (s *Service) ensureCategoryInStore(ctx context.Context, merchantID, storeID, categoryID uint64) error {
	db := txctx.From(ctx, s.db.DB)
	var id uint64
	err := db.QueryRowContext(ctx,
		`SELECT id FROM categories WHERE id = ? AND merchant_id = ? AND store_id = ?`,
		categoryID, merchantID, storeID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return apperr.Invalid("商品分类无效")
	}
	if err != nil {
		return err
	}
	return nil
}

func (s *Service) ensureProductExists(ctx context.Context, merchantID, productID uint64) error {
	db := txctx.From(ctx, s.db.DB)
	var id uint64
	err := db.QueryRowContext(ctx,
		`SELECT id FROM products WHERE id = ? AND merchant_id = ? AND deleted_at IS NULL`,
		productID, merchantID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return apperr.NotFound("商品不存在")
	}
	if err != nil {
		return err
	}
	return nil
}

func (s *Service) findProduct(ctx context.Context, merchantID, productID uint64) (*Product, error) {
	db := txctx.From(ctx, s.db.DB)
	row := db.QueryRowContext(ctx,
		`SELECT p.id, p.name, p.flavor_note, p.category_id, c.name, p.base_price_cents, p.image_url, p.temperature_type, p.status,
		        (SELECT COALESCE(SUM(oi.qty), 0)
		         FROM order_items oi
		         JOIN orders o ON o.id = oi.order_id
		         WHERE oi.product_id = p.id AND o.store_id = p.store_id
		           AND o.status <> 'cancelled'
		           AND o.created_at >= DATE_SUB(NOW(), INTERVAL 7 DAY)) AS sold_7d
		 FROM products p
		 JOIN categories c ON c.id = p.category_id
		 WHERE p.id = ? AND p.merchant_id = ? AND p.deleted_at IS NULL`, productID, merchantID)
	var product Product
	err := row.Scan(
		&product.ID, &product.Name, &product.FlavorNote, &product.CategoryID, &product.CategoryName,
		&product.BasePriceCents, &product.ImageURL, &product.TemperatureType, &product.Status, &product.Sold7d,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.NotFound("商品不存在")
	}
	if err != nil {
		return nil, err
	}
	return &product, nil
}

func normalizeAndValidateProduct(in *ProductInput) error {
	in.Name = strings.TrimSpace(in.Name)
	in.FlavorNote = strings.TrimSpace(in.FlavorNote)
	in.ImageURL = strings.TrimSpace(in.ImageURL)
	in.TemperatureType = strings.TrimSpace(in.TemperatureType)

	if in.Name == "" || utf8.RuneCountInString(in.Name) > 32 {
		return apperr.Invalid("商品名称不能为空且不超过 32 个字")
	}
	if in.FlavorNote == "" || utf8.RuneCountInString(in.FlavorNote) > 64 {
		return apperr.Invalid("风味描述不能为空且不超过 64 个字")
	}
	if in.CategoryID == 0 {
		return apperr.Invalid("请选择商品分类")
	}
	if in.BasePriceCents <= 0 || in.BasePriceCents > 99900 {
		return apperr.Invalid("售价需在 0.01-999 元之间")
	}
	if len(in.ImageURL) > 255 {
		return apperr.Invalid("配图地址过长")
	}
	if in.TemperatureType == "" {
		in.TemperatureType = "hot"
	}
	if in.TemperatureType != "hot" && in.TemperatureType != "cold" && in.TemperatureType != "both" {
		return apperr.Invalid("饮品温度类型无效")
	}
	return nil
}
