package ordering

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"doppio/server/internal/apperr"
	"doppio/server/internal/module/account"
	"doppio/server/internal/module/merchant"
	"doppio/server/internal/module/shared/event"
	"doppio/server/internal/module/shared/statscache"
	"doppio/server/internal/txctx"
)

const (
	ActionAccept           = "accept"
	ActionReject           = "reject"
	ActionReady            = "ready"
	ActionStartDelivery    = "start_delivery"
	ActionCompletePickup   = "complete_pickup"
	ActionCompleteDelivery = "complete_delivery"
)

type MerchantOrderListInput struct {
	Status   string
	Keyword  string
	Page     int
	PageSize int
}

// ListMerchantOrders 分页查询当前商家订单，支持状态筛选与按订单号/商品/顾客搜索，并返回待接单总数。
func (s *Service) ListMerchantOrders(ctx context.Context, merchantID uint64, in MerchantOrderListInput) ([]*Order, int64, int64, error) {
	in.Status = strings.TrimSpace(in.Status)
	in.Keyword = strings.TrimSpace(in.Keyword)
	if in.Page < 1 {
		in.Page = 1
	}
	if in.PageSize < 1 {
		in.PageSize = 10
	}
	if in.Status != "" && !validOrderStatus(in.Status) {
		return nil, 0, 0, apperr.Invalid("订单状态筛选无效")
	}

	conditions := []string{"merchant_id = ?"}
	args := []any{merchantID}
	if in.Status != "" {
		conditions = append(conditions, "status = ?")
		args = append(args, in.Status)
	}
	if in.Keyword != "" {
		like := "%" + in.Keyword + "%"
		keywordConditions := []string{
			"order_no LIKE ?",
			"EXISTS (SELECT 1 FROM order_items oi WHERE oi.order_id = orders.id AND oi.product_name LIKE ?)",
		}
		keywordArgs := []any{like, like}
		if s.customers != nil {
			briefs, err := s.customers.SearchCustomerBriefs(ctx, in.Keyword)
			if err != nil {
				return nil, 0, 0, err
			}
			if len(briefs) > 0 {
				placeholders := make([]string, 0, len(briefs))
				for _, brief := range briefs {
					placeholders = append(placeholders, "?")
					keywordArgs = append(keywordArgs, brief.ID)
				}
				keywordConditions = append(keywordConditions,
					fmt.Sprintf("customer_id IN (%s)", strings.Join(placeholders, ",")))
			}
		}
		conditions = append(conditions, "("+strings.Join(keywordConditions, " OR ")+")")
		args = append(args, keywordArgs...)
	}
	whereClause := strings.Join(conditions, " AND ")

	db := txctx.From(ctx, s.db.DB)
	var total int64
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM orders WHERE "+whereClause, args...).Scan(&total); err != nil {
		return nil, 0, 0, err
	}
	var pendingCount int64
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM orders WHERE merchant_id = ? AND status = ?`,
		merchantID, StatusPendingAccept).Scan(&pendingCount); err != nil {
		return nil, 0, 0, err
	}

	listArgs := append(append([]any{}, args...), in.PageSize, (in.Page-1)*in.PageSize)
	rows, err := db.QueryContext(ctx,
		"SELECT "+orderSelectColumns+" FROM orders WHERE "+whereClause+" ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?",
		listArgs...)
	if err != nil {
		return nil, 0, 0, err
	}
	orders := make([]*Order, 0)
	for rows.Next() {
		order, err := scanOrder(rows)
		if err != nil {
			rows.Close()
			return nil, 0, 0, err
		}
		orders = append(orders, order)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, 0, 0, err
	}
	rows.Close()

	if err := s.attachListDetails(ctx, orders); err != nil {
		return nil, 0, 0, err
	}
	return orders, total, pendingCount, nil
}

func (s *Service) attachListDetails(ctx context.Context, orders []*Order) error {
	if len(orders) == 0 {
		return nil
	}
	db := txctx.From(ctx, s.db.DB)
	placeholders := make([]string, 0, len(orders))
	idArgs := make([]any, 0, len(orders))
	byID := make(map[uint64]*Order, len(orders))
	for _, order := range orders {
		placeholders = append(placeholders, "?")
		idArgs = append(idArgs, order.ID)
		order.Items = make([]OrderItem, 0)
		byID[order.ID] = order
	}
	rows, err := db.QueryContext(ctx,
		`SELECT order_id, product_id, product_name, image_url, spec_text, unit_price_cents, qty, line_amount_cents
		 FROM order_items WHERE order_id IN (`+strings.Join(placeholders, ",")+`) ORDER BY id ASC`, idArgs...)
	if err != nil {
		return err
	}
	for rows.Next() {
		var orderID uint64
		var item OrderItem
		if err := rows.Scan(&orderID, &item.ProductID, &item.ProductName, &item.ImageURL, &item.SpecText,
			&item.UnitPriceCents, &item.Qty, &item.LineAmountCents); err != nil {
			rows.Close()
			return err
		}
		if order := byID[orderID]; order != nil {
			order.Items = append(order.Items, item)
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	storeCache := make(map[uint64]*merchant.StoreForOrdering)
	customerCache := make(map[uint64]*account.CustomerBrief)
	for _, order := range orders {
		if _, loaded := storeCache[order.StoreID]; !loaded {
			if store, err := s.stores.GetStoreForOrdering(ctx, order.StoreID); err == nil {
				storeCache[order.StoreID] = store
			} else if _, ok := apperr.As(err); ok {
				storeCache[order.StoreID] = nil
			} else {
				return err
			}
		}
		if store := storeCache[order.StoreID]; store != nil {
			order.MerchantName = store.MerchantName
			order.StoreName = store.StoreName
			order.StoreAddress = store.Address
		}

		if s.customers != nil {
			if _, loaded := customerCache[order.CustomerID]; !loaded {
				if brief, err := s.customers.GetCustomerBrief(ctx, order.CustomerID); err == nil {
					customerCache[order.CustomerID] = brief
				} else if _, ok := apperr.As(err); ok {
					customerCache[order.CustomerID] = nil
				} else {
					return err
				}
			}
			if brief := customerCache[order.CustomerID]; brief != nil {
				order.CustomerName = brief.Name
				order.CustomerPhone = brief.Phone
			}
		}
	}
	return nil
}

// GetMerchantOrder 返回本商家一笔订单的详情。
func (s *Service) GetMerchantOrder(ctx context.Context, merchantID, orderID uint64) (*Order, error) {
	return s.findOrder(ctx, "id = ? AND merchant_id = ?", orderID, merchantID)
}

type orderTransition struct {
	from   string
	to     string
	mode   string
	remark string
	cancel bool
}

func resolveOrderTransition(action string) (orderTransition, error) {
	switch action {
	case ActionAccept:
		return orderTransition{from: StatusPendingAccept, to: StatusPreparing, remark: "接单"}, nil
	case ActionReject:
		return orderTransition{from: StatusPendingAccept, to: StatusCancelled, remark: "拒单", cancel: true}, nil
	case ActionReady:
		return orderTransition{from: StatusPreparing, to: StatusReady, mode: ModePickup, remark: "制作完成"}, nil
	case ActionStartDelivery:
		return orderTransition{from: StatusPreparing, to: StatusDelivering, mode: ModeDelivery, remark: "开始配送"}, nil
	case ActionCompletePickup:
		return orderTransition{from: StatusReady, to: StatusCompleted, mode: ModePickup, remark: "确认取餐"}, nil
	case ActionCompleteDelivery:
		return orderTransition{from: StatusDelivering, to: StatusCompleted, mode: ModeDelivery, remark: "确认送达"}, nil
	default:
		return orderTransition{}, apperr.Invalid("无效的订单操作")
	}
}

// ChangeOrderStatus 按履约方式推进订单状态；使用带当前状态条件的更新防止并发重复操作，并记录状态日志。
func (s *Service) ChangeOrderStatus(ctx context.Context, merchantID, orderID uint64, action string, operatorAdminID uint64) (*Order, error) {
	action = strings.TrimSpace(action)
	transition, err := resolveOrderTransition(action)
	if err != nil {
		return nil, err
	}

	var orderNo string
	var storeID uint64
	err = s.db.Transact(ctx, func(txCtx context.Context) error {
		db := txctx.From(txCtx, s.db.DB)
		var status, mode string
		err := db.QueryRowContext(txCtx,
			`SELECT order_no, status, fulfillment_mode, store_id FROM orders WHERE id = ? AND merchant_id = ?`,
			orderID, merchantID).Scan(&orderNo, &status, &mode, &storeID)
		if errors.Is(err, sql.ErrNoRows) {
			return apperr.NotFound("订单不存在")
		}
		if err != nil {
			return err
		}
		if status != transition.from || (transition.mode != "" && mode != transition.mode) {
			return apperr.Conflict("当前订单状态不允许该操作")
		}

		var res sql.Result
		if transition.cancel {
			res, err = db.ExecContext(txCtx,
				`UPDATE orders
				 SET status = ?, cancelled_at = NOW(), cancelled_by = 'merchant', cancel_reason = '商家拒单'
				 WHERE id = ? AND merchant_id = ? AND status = ? AND fulfillment_mode = ?`,
				transition.to, orderID, merchantID, transition.from, mode)
		} else {
			res, err = db.ExecContext(txCtx,
				`UPDATE orders SET status = ?
				 WHERE id = ? AND merchant_id = ? AND status = ? AND fulfillment_mode = ?`,
				transition.to, orderID, merchantID, transition.from, mode)
		}
		if err != nil {
			return err
		}
		affected, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if affected == 0 {
			return apperr.Conflict("订单状态已变化，请刷新后重试")
		}

		_, err = db.ExecContext(txCtx,
			`INSERT INTO order_status_logs (order_id, from_status, to_status, operator_type, operator_id, remark)
			 VALUES (?, ?, ?, 'merchant', ?, ?)`,
			orderID, transition.from, transition.to, operatorAdminID, transition.remark)
		return err
	})
	if err != nil {
		return nil, err
	}

	if s.events != nil {
		if transition.cancel {
			s.events.OrderCancelled(ctx, event.OrderCancelled{
				OrderID:     orderID,
				OrderNo:     orderNo,
				MerchantID:  merchantID,
				StoreID:     storeID,
				CancelledBy: "merchant",
			})
		} else {
			s.events.OrderStatusChanged(ctx, event.OrderStatusChanged{
				OrderID:    orderID,
				OrderNo:    orderNo,
				MerchantID: merchantID,
				StoreID:    storeID,
				FromStatus: transition.from,
				ToStatus:   transition.to,
				Operator:   "merchant",
			})
		}
	}
	s.invalidateStatsCache(ctx, merchantID)
	return s.GetMerchantOrder(ctx, merchantID, orderID)
}

// invalidateStatsCache 删除商家与平台概览缓存，使订单状态变更后概览结果及时更新。
func (s *Service) invalidateStatsCache(ctx context.Context, merchantID uint64) {
	statscache.Invalidate(ctx, s.rds, merchantID, s.now())
}

func validOrderStatus(status string) bool {
	switch status {
	case StatusPendingAccept, StatusPreparing, StatusReady, StatusDelivering, StatusCompleted, StatusCancelled:
		return true
	default:
		return false
	}
}
