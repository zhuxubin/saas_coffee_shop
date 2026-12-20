package txctx

import (
	"context"
	"database/sql"
)

// DBTX 是 *sql.DB 与 *sql.Tx 的公共子集，模块仓储统一通过它执行 SQL。
type DBTX interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type ctxKey struct{}

// With 把事务句柄放入上下文，供跨模块调用共享同一事务。
func With(ctx context.Context, db DBTX) context.Context {
	return context.WithValue(ctx, ctxKey{}, db)
}

// From 优先返回上下文中的事务句柄，否则返回默认句柄。
func From(ctx context.Context, fallback DBTX) DBTX {
	if db, ok := ctx.Value(ctxKey{}).(DBTX); ok && db != nil {
		return db
	}
	return fallback
}
