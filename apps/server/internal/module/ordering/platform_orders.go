package ordering

import (
	"context"
	"strings"

	"doppio/server/internal/apperr"
	"doppio/server/internal/txctx"
)

type PlatformOrderListInput struct {
	Status     string
	MerchantID *uint64
	Keyword    string
	Page       int
	PageSize   int
}

// ListPlatformOrders 跨商家分页查询平台订单，支持状态、商家筛选与按商家名/订单号/商品搜索。
func (s *Service) ListPlatformOrders(ctx context.Context, in PlatformOrderListInput) ([]*Order, int64, error) {
	in.Status = strings.TrimSpace(in.Status)
	in.Keyword = strings.TrimSpace(in.Keyword)
	if in.Page < 1 {
		in.Page = 1
	}
	if in.PageSize < 1 {
		in.PageSize = 10
	}
	if in.Status != "" && !validOrderStatus(in.Status) {
		return nil, 0, apperr.Invalid("订单状态筛选无效")
	}

	conditions := []string{"1 = 1"}
	args := make([]any, 0)
	if in.Status != "" {
		conditions = append(conditions, "status = ?")
		args = append(args, in.Status)
	}
	if in.MerchantID != nil {
		if *in.MerchantID == 0 {
			return nil, 0, apperr.Invalid("商家 ID 无效")
		}
		conditions = append(conditions, "merchant_id = ?")
		args = append(args, *in.MerchantID)
	}
	if in.Keyword != "" {
		like := "%" + in.Keyword + "%"
		keywordConditions := []string{
			"order_no LIKE ?",
			"EXISTS (SELECT 1 FROM order_items oi WHERE oi.order_id = orders.id AND oi.product_name LIKE ?)",
		}
		keywordArgs := []any{like, like}
		merchantIDs, err := s.stores.SearchMerchantIDs(ctx, in.Keyword)
		if err != nil {
			return nil, 0, err
		}
		if len(merchantIDs) > 0 {
			placeholders := make([]string, 0, len(merchantIDs))
			for _, id := range merchantIDs {
				placeholders = append(placeholders, "?")
				keywordArgs = append(keywordArgs, id)
			}
			keywordConditions = append(keywordConditions,
				"merchant_id IN ("+strings.Join(placeholders, ",")+")")
		}
		conditions = append(conditions, "("+strings.Join(keywordConditions, " OR ")+")")
		args = append(args, keywordArgs...)
	}
	whereClause := strings.Join(conditions, " AND ")

	db := txctx.From(ctx, s.db.DB)
	var total int64
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM orders WHERE "+whereClause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	listArgs := append(append([]any{}, args...), in.PageSize, (in.Page-1)*in.PageSize)
	rows, err := db.QueryContext(ctx,
		"SELECT "+orderSelectColumns+" FROM orders WHERE "+whereClause+" ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?",
		listArgs...)
	if err != nil {
		return nil, 0, err
	}
	orders := make([]*Order, 0)
	for rows.Next() {
		order, err := scanOrder(rows)
		if err != nil {
			rows.Close()
			return nil, 0, err
		}
		orders = append(orders, order)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, 0, err
	}
	rows.Close()

	if err := s.attachListDetails(ctx, orders); err != nil {
		return nil, 0, err
	}
	return orders, total, nil
}

// GetPlatformOrder 返回平台管理员可查看的任意订单详情（只读）。
func (s *Service) GetPlatformOrder(ctx context.Context, orderID uint64) (*Order, error) {
	return s.findOrder(ctx, "id = ?", orderID)
}
