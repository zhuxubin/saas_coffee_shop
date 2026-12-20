package event

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
)

// OrderCreated 是订单提交成功后的领域事件。
type OrderCreated struct {
	OrderID    uint64
	OrderNo    string
	MerchantID uint64
	StoreID    uint64
	CustomerID uint64
}

// OrderStatusChanged 是订单履约状态变更后的领域事件。
type OrderStatusChanged struct {
	OrderID    uint64
	OrderNo    string
	MerchantID uint64
	StoreID    uint64
	FromStatus string
	ToStatus   string
	Operator   string
}

// OrderCancelled 是订单取消（顾客取消或商家拒单）后的领域事件。
type OrderCancelled struct {
	OrderID     uint64
	OrderNo     string
	MerchantID  uint64
	StoreID     uint64
	CustomerID  uint64
	CancelledBy string
}

// Publisher 定义领域事件发布接口；后续接入 RabbitMQ 时替换实现即可。
type Publisher interface {
	OrderCreated(ctx context.Context, evt OrderCreated)
	OrderStatusChanged(ctx context.Context, evt OrderStatusChanged)
	OrderCancelled(ctx context.Context, evt OrderCancelled)
}

// InProcessPublisher 是进程内默认实现，仅记录日志。
type InProcessPublisher struct{}

func (InProcessPublisher) OrderCreated(_ context.Context, evt OrderCreated) {
	logx.Infof("event order.created order_id=%d order_no=%s merchant_id=%d store_id=%d customer_id=%d",
		evt.OrderID, evt.OrderNo, evt.MerchantID, evt.StoreID, evt.CustomerID)
}

func (InProcessPublisher) OrderStatusChanged(_ context.Context, evt OrderStatusChanged) {
	logx.Infof("event order.status_changed order_id=%d order_no=%s %s->%s operator=%s",
		evt.OrderID, evt.OrderNo, evt.FromStatus, evt.ToStatus, evt.Operator)
}

func (InProcessPublisher) OrderCancelled(_ context.Context, evt OrderCancelled) {
	logx.Infof("event order.cancelled order_id=%d order_no=%s cancelled_by=%s",
		evt.OrderID, evt.OrderNo, evt.CancelledBy)
}
