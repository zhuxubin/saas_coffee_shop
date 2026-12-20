package ordering

import (
	"context"
	"database/sql"
	"errors"

	"doppio/server/internal/apperr"
	"doppio/server/internal/module/shared/event"
	"doppio/server/internal/txctx"
)

// ListCustomerOrders 返回当前顾客的订单列表，按下单时间倒序分页。
func (s *Service) ListCustomerOrders(ctx context.Context, customerID uint64, page, pageSize int) ([]*Order, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	db := txctx.From(ctx, s.db.DB)
	var total int64
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM orders WHERE customer_id = ?`, customerID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := db.QueryContext(ctx,
		"SELECT "+orderSelectColumns+" FROM orders WHERE customer_id = ? ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?",
		customerID, pageSize, (page-1)*pageSize)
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

// CancelCustomerOrder 顾客仅可在待接单阶段取消自己的订单，条件更新防止与商家操作并发冲突。
func (s *Service) CancelCustomerOrder(ctx context.Context, customerID, orderID uint64) (*Order, error) {
	var orderNo string
	var merchantID, storeID uint64
	err := s.db.Transact(ctx, func(txCtx context.Context) error {
		db := txctx.From(txCtx, s.db.DB)
		var status string
		err := db.QueryRowContext(txCtx,
			`SELECT order_no, status, merchant_id, store_id FROM orders WHERE id = ? AND customer_id = ?`,
			orderID, customerID).Scan(&orderNo, &status, &merchantID, &storeID)
		if errors.Is(err, sql.ErrNoRows) {
			return apperr.NotFound("订单不存在")
		}
		if err != nil {
			return err
		}
		if status != StatusPendingAccept {
			return apperr.Conflict("当前订单状态不可取消")
		}

		res, err := db.ExecContext(txCtx,
			`UPDATE orders
			 SET status = ?, cancelled_at = NOW(), cancelled_by = 'customer', cancel_reason = '顾客取消'
			 WHERE id = ? AND customer_id = ? AND status = ?`,
			StatusCancelled, orderID, customerID, StatusPendingAccept)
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
			 VALUES (?, ?, ?, 'customer', ?, '顾客取消')`,
			orderID, StatusPendingAccept, StatusCancelled, customerID)
		return err
	})
	if err != nil {
		return nil, err
	}

	if s.events != nil {
		s.events.OrderCancelled(ctx, event.OrderCancelled{
			OrderID:     orderID,
			OrderNo:     orderNo,
			MerchantID:  merchantID,
			StoreID:     storeID,
			CancelledBy: "customer",
		})
	}
	s.invalidateStatsCache(ctx, merchantID)
	return s.GetCustomerOrder(ctx, customerID, orderID)
}
