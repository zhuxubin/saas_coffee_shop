package account

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"doppio/server/internal/apperr"
	"doppio/server/internal/txctx"
)

// CustomerBrief 是订单等场景展示顾客身份所需的最小信息。
type CustomerBrief struct {
	ID    uint64
	Name  string
	Phone string
}

// GetCustomerBrief 返回顾客的姓名与手机号。
func (s *Service) GetCustomerBrief(ctx context.Context, customerID uint64) (*CustomerBrief, error) {
	db := txctx.From(ctx, s.db.DB)
	var brief CustomerBrief
	err := db.QueryRowContext(ctx,
		`SELECT id, name, phone FROM customers WHERE id = ?`, customerID).
		Scan(&brief.ID, &brief.Name, &brief.Phone)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.NotFound("顾客不存在")
	}
	if err != nil {
		return nil, err
	}
	return &brief, nil
}

// SearchCustomerBriefs 按姓名或手机号模糊搜索顾客，供商家/平台按顾客搜索订单。
func (s *Service) SearchCustomerBriefs(ctx context.Context, keyword string) ([]CustomerBrief, error) {
	keyword = strings.TrimSpace(keyword)
	if keyword == "" {
		return []CustomerBrief{}, nil
	}
	db := txctx.From(ctx, s.db.DB)
	like := "%" + keyword + "%"
	rows, err := db.QueryContext(ctx,
		`SELECT id, name, phone FROM customers
		 WHERE name LIKE ? OR phone LIKE ?
		 ORDER BY id DESC LIMIT 100`, like, like)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	briefs := make([]CustomerBrief, 0)
	for rows.Next() {
		var brief CustomerBrief
		if err := rows.Scan(&brief.ID, &brief.Name, &brief.Phone); err != nil {
			return nil, err
		}
		briefs = append(briefs, brief)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return briefs, nil
}
