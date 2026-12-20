package account

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"unicode/utf8"

	"doppio/server/internal/apperr"
	"doppio/server/internal/txctx"
)

type Address struct {
	ID            uint64
	CustomerID    uint64
	ContactName   string
	ContactPhone  string
	DetailAddress string
	IsDefault     bool
}

type AddressInput struct {
	ContactName   string `json:"contact_name"`
	ContactPhone  string `json:"contact_phone"`
	DetailAddress string `json:"detail_address"`
	IsDefault     bool   `json:"is_default"`
}

// OrderAddress 是下单时用于生成配送地址快照的收货地址。
type OrderAddress struct {
	ID            uint64
	ContactName   string
	ContactPhone  string
	DetailAddress string
}

// ListAddresses 返回顾客全部收货地址，默认地址排在最前。
func (s *Service) ListAddresses(ctx context.Context, customerID uint64) ([]Address, error) {
	db := txctx.From(ctx, s.db.DB)
	rows, err := db.QueryContext(ctx,
		`SELECT id, customer_id, contact_name, contact_phone, detail_address, is_default
		 FROM customer_addresses
		 WHERE customer_id = ?
		 ORDER BY is_default DESC, id DESC`, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	addresses := make([]Address, 0)
	for rows.Next() {
		var address Address
		if err := rows.Scan(&address.ID, &address.CustomerID, &address.ContactName,
			&address.ContactPhone, &address.DetailAddress, &address.IsDefault); err != nil {
			return nil, err
		}
		addresses = append(addresses, address)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return addresses, nil
}

// CreateAddress 新增收货地址；首个地址自动设为默认。
func (s *Service) CreateAddress(ctx context.Context, customerID uint64, in AddressInput) (*Address, error) {
	if err := normalizeAndValidateAddress(&in); err != nil {
		return nil, err
	}
	var addressID uint64
	err := s.db.Transact(ctx, func(txCtx context.Context) error {
		db := txctx.From(txCtx, s.db.DB)
		var count int
		if err := db.QueryRowContext(txCtx,
			`SELECT COUNT(*) FROM customer_addresses WHERE customer_id = ?`, customerID).Scan(&count); err != nil {
			return err
		}
		isDefault := in.IsDefault || count == 0
		if isDefault {
			if _, err := db.ExecContext(txCtx,
				`UPDATE customer_addresses SET is_default = 0 WHERE customer_id = ?`, customerID); err != nil {
				return err
			}
		}
		res, err := db.ExecContext(txCtx,
			`INSERT INTO customer_addresses (customer_id, contact_name, contact_phone, detail_address, is_default)
			 VALUES (?, ?, ?, ?, ?)`,
			customerID, in.ContactName, in.ContactPhone, in.DetailAddress, isDefault)
		if err != nil {
			return err
		}
		lastID, err := res.LastInsertId()
		if err != nil {
			return err
		}
		addressID = uint64(lastID)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.findAddress(ctx, customerID, addressID)
}

// UpdateAddress 修改收货地址；仅当显式设为默认时变更默认地址，避免出现无默认地址。
func (s *Service) UpdateAddress(ctx context.Context, customerID, addressID uint64, in AddressInput) (*Address, error) {
	if err := normalizeAndValidateAddress(&in); err != nil {
		return nil, err
	}
	err := s.db.Transact(ctx, func(txCtx context.Context) error {
		db := txctx.From(txCtx, s.db.DB)
		if err := ensureAddressExists(txCtx, db, customerID, addressID); err != nil {
			return err
		}
		if in.IsDefault {
			if _, err := db.ExecContext(txCtx,
				`UPDATE customer_addresses SET is_default = 0 WHERE customer_id = ?`, customerID); err != nil {
				return err
			}
			if _, err := db.ExecContext(txCtx,
				`UPDATE customer_addresses
				 SET contact_name = ?, contact_phone = ?, detail_address = ?, is_default = 1
				 WHERE id = ? AND customer_id = ?`,
				in.ContactName, in.ContactPhone, in.DetailAddress, addressID, customerID); err != nil {
				return err
			}
			return nil
		}
		_, err := db.ExecContext(txCtx,
			`UPDATE customer_addresses
			 SET contact_name = ?, contact_phone = ?, detail_address = ?
			 WHERE id = ? AND customer_id = ?`,
			in.ContactName, in.ContactPhone, in.DetailAddress, addressID, customerID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return s.findAddress(ctx, customerID, addressID)
}

// SetDefaultAddress 将指定地址设为默认地址。
func (s *Service) SetDefaultAddress(ctx context.Context, customerID, addressID uint64) (*Address, error) {
	err := s.db.Transact(ctx, func(txCtx context.Context) error {
		db := txctx.From(txCtx, s.db.DB)
		if err := ensureAddressExists(txCtx, db, customerID, addressID); err != nil {
			return err
		}
		if _, err := db.ExecContext(txCtx,
			`UPDATE customer_addresses SET is_default = 0 WHERE customer_id = ?`, customerID); err != nil {
			return err
		}
		_, err := db.ExecContext(txCtx,
			`UPDATE customer_addresses SET is_default = 1 WHERE id = ? AND customer_id = ?`,
			addressID, customerID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return s.findAddress(ctx, customerID, addressID)
}

// DeleteAddress 删除收货地址；删除默认地址后自动将剩余最早的一条设为默认。
func (s *Service) DeleteAddress(ctx context.Context, customerID, addressID uint64) error {
	return s.db.Transact(ctx, func(txCtx context.Context) error {
		db := txctx.From(txCtx, s.db.DB)
		var wasDefault bool
		err := db.QueryRowContext(txCtx,
			`SELECT is_default FROM customer_addresses WHERE id = ? AND customer_id = ?`,
			addressID, customerID).Scan(&wasDefault)
		if errors.Is(err, sql.ErrNoRows) {
			return apperr.NotFound("收货地址不存在")
		}
		if err != nil {
			return err
		}
		if _, err := db.ExecContext(txCtx,
			`DELETE FROM customer_addresses WHERE id = ? AND customer_id = ?`, addressID, customerID); err != nil {
			return err
		}
		if !wasDefault {
			return nil
		}
		var nextID uint64
		err = db.QueryRowContext(txCtx,
			`SELECT id FROM customer_addresses WHERE customer_id = ? ORDER BY id ASC LIMIT 1`, customerID).Scan(&nextID)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		_, err = db.ExecContext(txCtx,
			`UPDATE customer_addresses SET is_default = 1 WHERE id = ?`, nextID)
		return err
	})
}

// GetAddressForOrder 校验地址归属当前顾客并返回下单快照所需字段。
func (s *Service) GetAddressForOrder(ctx context.Context, customerID, addressID uint64) (*OrderAddress, error) {
	db := txctx.From(ctx, s.db.DB)
	var address OrderAddress
	err := db.QueryRowContext(ctx,
		`SELECT id, contact_name, contact_phone, detail_address
		 FROM customer_addresses WHERE id = ? AND customer_id = ?`,
		addressID, customerID).Scan(&address.ID, &address.ContactName, &address.ContactPhone, &address.DetailAddress)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.NotFound("收货地址不存在，请重新选择")
	}
	if err != nil {
		return nil, err
	}
	return &address, nil
}

func (s *Service) findAddress(ctx context.Context, customerID, addressID uint64) (*Address, error) {
	db := txctx.From(ctx, s.db.DB)
	var address Address
	err := db.QueryRowContext(ctx,
		`SELECT id, customer_id, contact_name, contact_phone, detail_address, is_default
		 FROM customer_addresses WHERE id = ? AND customer_id = ?`,
		addressID, customerID).Scan(&address.ID, &address.CustomerID, &address.ContactName,
		&address.ContactPhone, &address.DetailAddress, &address.IsDefault)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.NotFound("收货地址不存在")
	}
	if err != nil {
		return nil, err
	}
	return &address, nil
}

func ensureAddressExists(ctx context.Context, db txctx.DBTX, customerID, addressID uint64) error {
	var id uint64
	err := db.QueryRowContext(ctx,
		`SELECT id FROM customer_addresses WHERE id = ? AND customer_id = ?`, addressID, customerID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return apperr.NotFound("收货地址不存在")
	}
	return err
}

func normalizeAndValidateAddress(in *AddressInput) error {
	in.ContactName = strings.TrimSpace(in.ContactName)
	in.ContactPhone = strings.TrimSpace(in.ContactPhone)
	in.DetailAddress = strings.TrimSpace(in.DetailAddress)

	if in.ContactName == "" || utf8.RuneCountInString(in.ContactName) > 32 {
		return apperr.Invalid("联系人不能为空且不超过 32 个字")
	}
	if !phonePattern.MatchString(in.ContactPhone) {
		return apperr.Invalid("请输入正确的手机号")
	}
	if in.DetailAddress == "" || utf8.RuneCountInString(in.DetailAddress) > 128 {
		return apperr.Invalid("详细地址不能为空且不超过 128 个字")
	}
	return nil
}
