package account

import (
	"context"
	"errors"

	"doppio/server/internal/apperr"
	"doppio/server/internal/txctx"
)

// FavoriteProductResolver 校验商品是否可被收藏并返回其商家与门店归属。
type FavoriteProductResolver interface {
	ResolveProductForFavorite(ctx context.Context, productID uint64) (merchantID, storeID uint64, err error)
}

type FavoriteItem struct {
	ProductID       uint64
	MerchantID      uint64
	StoreID         uint64
	MerchantName    string
	StoreName       string
	Name            string
	FlavorNote      string
	BasePriceCents  int64
	ImageURL        string
	TemperatureType string
	Status          string
}

// ListFavorites 返回顾客收藏的商品，按收藏时间倒序并附带商品归属的门店与商家信息。
func (s *Service) ListFavorites(ctx context.Context, customerID uint64) ([]FavoriteItem, error) {
	db := txctx.From(ctx, s.db.DB)
	rows, err := db.QueryContext(ctx,
		`SELECT f.product_id, f.merchant_id, f.store_id, m.name, s.name,
		        p.name, p.flavor_note, p.base_price_cents, p.image_url, p.temperature_type, p.status
		 FROM customer_favorites f
		 JOIN products p ON p.id = f.product_id AND p.deleted_at IS NULL
		 JOIN stores s ON s.id = f.store_id
		 JOIN merchants m ON m.id = f.merchant_id
		 WHERE f.customer_id = ?
		 ORDER BY f.created_at DESC, f.id DESC`, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]FavoriteItem, 0)
	for rows.Next() {
		var item FavoriteItem
		if err := rows.Scan(
			&item.ProductID, &item.MerchantID, &item.StoreID, &item.MerchantName, &item.StoreName,
			&item.Name, &item.FlavorNote, &item.BasePriceCents, &item.ImageURL, &item.TemperatureType, &item.Status,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

// AddFavorite 幂等收藏商品：商品须存在且所属门店与商家营业中。
func (s *Service) AddFavorite(ctx context.Context, customerID, productID uint64) error {
	if s.favoriteProducts == nil {
		return apperr.Internal("收藏服务未就绪", errors.New("favorite product resolver is not configured"))
	}
	merchantID, storeID, err := s.favoriteProducts.ResolveProductForFavorite(ctx, productID)
	if err != nil {
		return err
	}
	db := txctx.From(ctx, s.db.DB)
	_, err = db.ExecContext(ctx,
		`INSERT INTO customer_favorites (customer_id, merchant_id, store_id, product_id)
		 VALUES (?, ?, ?, ?)
		 ON DUPLICATE KEY UPDATE merchant_id = VALUES(merchant_id), store_id = VALUES(store_id)`,
		customerID, merchantID, storeID, productID)
	return err
}

// RemoveFavorite 幂等取消收藏。
func (s *Service) RemoveFavorite(ctx context.Context, customerID, productID uint64) error {
	db := txctx.From(ctx, s.db.DB)
	_, err := db.ExecContext(ctx,
		`DELETE FROM customer_favorites WHERE customer_id = ? AND product_id = ?`,
		customerID, productID)
	return err
}
