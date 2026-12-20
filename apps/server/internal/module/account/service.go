package account

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"strings"
	"time"

	"doppio/server/internal/apperr"
	"doppio/server/internal/database"
	"doppio/server/internal/security"
	"doppio/server/internal/txctx"

	"github.com/go-sql-driver/mysql"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

var (
	usernamePattern = regexp.MustCompile(`^[A-Za-z0-9_]{3,32}$`)
	phonePattern    = regexp.MustCompile(`^1[3-9]\d{9}$`)
)

const (
	mockSMSCode          = "123456"
	loginCodeTTLSeconds  = 300
	sendCodeLimitSeconds = 60
)

type AdminUser struct {
	ID           uint64
	MerchantID   *uint64
	Username     string
	PasswordHash string
	Role         string
	Name         string
	Phone        string
	Status       string
	CreatedAt    time.Time
}

type Service struct {
	db               *database.DB
	adminTokens      *security.TokenManager
	merchantTokens   *security.TokenManager
	customerTokens   *security.TokenManager
	rds              *redis.Redis
	favoriteProducts FavoriteProductResolver
}

func NewService(
	db *database.DB,
	adminTokens, merchantTokens, customerTokens *security.TokenManager,
	rds *redis.Redis,
	favoriteProducts FavoriteProductResolver,
) *Service {
	return &Service{
		db:               db,
		adminTokens:      adminTokens,
		merchantTokens:   merchantTokens,
		customerTokens:   customerTokens,
		rds:              rds,
		favoriteProducts: favoriteProducts,
	}
}

// AuthenticatePlatformAdmin 校验平台管理员账号密码，仅允许 platform_admin 登录平台管理中心。
func (s *Service) AuthenticatePlatformAdmin(ctx context.Context, username, password string) (*AdminUser, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return nil, apperr.Invalid("请输入账号和密码")
	}

	user, err := s.findByUsername(ctx, username)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.Unauthorized("账号或密码错误")
	}
	if err != nil {
		return nil, err
	}
	if !security.CheckPassword(user.PasswordHash, password) {
		return nil, apperr.Unauthorized("账号或密码错误")
	}
	if user.Status != "enabled" {
		return nil, apperr.Forbidden("账号已停用")
	}
	if user.Role != security.RolePlatformAdmin {
		return nil, apperr.Forbidden("该账号无权登录平台管理中心")
	}

	db := txctx.From(ctx, s.db.DB)
	if _, err := db.ExecContext(ctx, `UPDATE admin_users SET last_login_at = NOW() WHERE id = ?`, user.ID); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *Service) GetAdminByID(ctx context.Context, id uint64) (*AdminUser, error) {
	db := txctx.From(ctx, s.db.DB)
	row := db.QueryRowContext(ctx,
		`SELECT id, merchant_id, username, password_hash, role, name, phone, status, created_at
		 FROM admin_users WHERE id = ?`, id)
	user, err := scanAdminUser(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.NotFound("账号不存在")
	}
	if err != nil {
		return nil, err
	}
	return user, nil
}

// IssueToken 为平台管理员签发 JWT（使用平台密钥）。
func (s *Service) IssueToken(user *AdminUser) (string, error) {
	return s.adminTokens.IssueAdminToken(user.ID, user.Role, user.MerchantID)
}

// IssueMerchantToken 为商家负责人签发 JWT（使用商家独立密钥）。
func (s *Service) IssueMerchantToken(user *AdminUser) (string, error) {
	if user.MerchantID == nil {
		return "", apperr.Forbidden("该账号未关联商家")
	}
	return s.merchantTokens.IssueAdminToken(user.ID, user.Role, user.MerchantID)
}

// AuthenticateMerchantOwner 校验商家负责人账号密码与商家状态，仅营业中的商家可登录。
func (s *Service) AuthenticateMerchantOwner(ctx context.Context, username, password string) (*AdminUser, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return nil, apperr.Invalid("请输入账号和密码")
	}

	user, err := s.findByUsername(ctx, username)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.Unauthorized("账号或密码错误")
	}
	if err != nil {
		return nil, err
	}
	if !security.CheckPassword(user.PasswordHash, password) {
		return nil, apperr.Unauthorized("账号或密码错误")
	}
	if user.Status != "enabled" {
		return nil, apperr.Forbidden("账号已停用")
	}
	if user.Role != security.RoleMerchantOwner || user.MerchantID == nil {
		return nil, apperr.Forbidden("该账号不是商家负责人账号")
	}

	merchantStatus, err := s.merchantStatus(ctx, *user.MerchantID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.Forbidden("所属商家不存在")
	}
	if err != nil {
		return nil, err
	}
	switch merchantStatus {
	case merchantActive:
	case merchantPending:
		return nil, apperr.Forbidden("商家尚未通过审核")
	case merchantDisabled:
		return nil, apperr.Forbidden("商家已停用")
	default:
		return nil, apperr.Forbidden("商家状态异常")
	}

	db := txctx.From(ctx, s.db.DB)
	if _, err := db.ExecContext(ctx, `UPDATE admin_users SET last_login_at = NOW() WHERE id = ?`, user.ID); err != nil {
		return nil, err
	}
	return user, nil
}

const (
	merchantPending  = "pending"
	merchantActive   = "active"
	merchantDisabled = "disabled"
)

// EnsureMerchantSession 在每个商家端请求上校验账号与商家当前状态，停用后已有登录态立即失效。
func (s *Service) EnsureMerchantSession(ctx context.Context, adminUserID, merchantID uint64) error {
	db := txctx.From(ctx, s.db.DB)
	var userStatus, role, merchantStatus string
	err := db.QueryRowContext(ctx,
		`SELECT u.status, u.role, m.status
		 FROM admin_users u
		 JOIN merchants m ON m.id = ? AND m.deleted_at IS NULL
		 WHERE u.id = ? AND u.merchant_id = ?`,
		merchantID, adminUserID, merchantID).Scan(&userStatus, &role, &merchantStatus)
	if errors.Is(err, sql.ErrNoRows) {
		return apperr.Unauthorized("登录已失效，请重新登录")
	}
	if err != nil {
		return err
	}
	if userStatus != "enabled" {
		return apperr.Forbidden("账号已停用")
	}
	if role != security.RoleMerchantOwner {
		return apperr.Forbidden("无权访问商家工作台")
	}
	if merchantStatus != merchantActive {
		return apperr.Forbidden("商家已停用或未通过审核")
	}
	return nil
}

func (s *Service) merchantStatus(ctx context.Context, merchantID uint64) (string, error) {
	db := txctx.From(ctx, s.db.DB)
	var status string
	err := db.QueryRowContext(ctx,
		`SELECT status FROM merchants WHERE id = ? AND deleted_at IS NULL`, merchantID).Scan(&status)
	return status, err
}

type CreateOwnerInput struct {
	MerchantID uint64
	Username   string
	Password   string
	Name       string
	Phone      string
}

// CreateMerchantOwner 在给定事务上下文中为商家创建负责人账号。
func (s *Service) CreateMerchantOwner(ctx context.Context, in CreateOwnerInput) (uint64, error) {
	username := strings.TrimSpace(in.Username)
	if !usernamePattern.MatchString(username) {
		return 0, apperr.Invalid("登录账号需为 3-32 位字母、数字或下划线")
	}
	if len(in.Password) < 6 || len(in.Password) > 64 {
		return 0, apperr.Invalid("初始密码长度需为 6-64 位")
	}
	hash, err := security.HashPassword(in.Password)
	if err != nil {
		return 0, apperr.Internal("密码加密失败", err)
	}

	db := txctx.From(ctx, s.db.DB)
	res, err := db.ExecContext(ctx,
		`INSERT INTO admin_users (merchant_id, username, password_hash, role, name, phone, status)
		 VALUES (?, ?, ?, ?, ?, ?, 'enabled')`,
		in.MerchantID, username, hash, security.RoleMerchantOwner, in.Name, in.Phone)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return 0, apperr.Conflict("登录账号已存在")
		}
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return uint64(id), nil
}

type Customer struct {
	ID        uint64
	Phone     string
	Name      string
	Status    string
	CreatedAt time.Time
}

// SendLoginCode 发送顾客登录验证码：一期验证码为固定 mock 码，存入 Redis 并限制发送频率。
func (s *Service) SendLoginCode(ctx context.Context, phone string) (int, error) {
	phone = strings.TrimSpace(phone)
	if !phonePattern.MatchString(phone) {
		return 0, apperr.Invalid("请输入正确的手机号")
	}
	ok, err := s.rds.SetnxExCtx(ctx, "sms:limit:"+phone, "1", sendCodeLimitSeconds)
	if err != nil {
		return 0, apperr.Internal("验证码发送失败", err)
	}
	if !ok {
		return 0, apperr.TooManyRequests("验证码发送过于频繁，请稍后再试")
	}
	if err := s.rds.SetexCtx(ctx, "sms:code:"+phone, mockSMSCode, loginCodeTTLSeconds); err != nil {
		return 0, apperr.Internal("验证码发送失败", err)
	}
	logx.Infof("mock sms code for %s: %s", phone, mockSMSCode)
	return loginCodeTTLSeconds, nil
}

// LoginCustomer 校验验证码并登录顾客，首次登录自动创建顾客档案。
func (s *Service) LoginCustomer(ctx context.Context, phone, code string) (*Customer, string, error) {
	phone = strings.TrimSpace(phone)
	code = strings.TrimSpace(code)
	if !phonePattern.MatchString(phone) {
		return nil, "", apperr.Invalid("请输入正确的手机号")
	}
	if code == "" {
		return nil, "", apperr.Invalid("请输入验证码")
	}

	stored, err := s.rds.GetCtx(ctx, "sms:code:"+phone)
	if errors.Is(err, redis.Nil) {
		return nil, "", apperr.Unauthorized("验证码错误或已过期")
	}
	if err != nil {
		return nil, "", apperr.Internal("验证码校验失败", err)
	}
	if stored != code {
		return nil, "", apperr.Unauthorized("验证码错误或已过期")
	}
	if _, err := s.rds.DelCtx(ctx, "sms:code:"+phone); err != nil {
		return nil, "", apperr.Internal("验证码校验失败", err)
	}

	db := txctx.From(ctx, s.db.DB)
	if _, err := db.ExecContext(ctx,
		`INSERT INTO customers (phone) VALUES (?) ON DUPLICATE KEY UPDATE phone = VALUES(phone)`, phone); err != nil {
		return nil, "", err
	}
	if _, err := db.ExecContext(ctx,
		`UPDATE customers SET last_login_at = NOW() WHERE phone = ?`, phone); err != nil {
		return nil, "", err
	}

	customer, err := s.findCustomerByPhone(ctx, phone)
	if err != nil {
		return nil, "", err
	}
	if customer.Status != "active" {
		return nil, "", apperr.Forbidden("账号已停用")
	}
	token, err := s.customerTokens.IssueCustomerToken(customer.ID)
	if err != nil {
		return nil, "", apperr.Internal("登录失败", err)
	}
	return customer, token, nil
}

func (s *Service) GetCustomerByID(ctx context.Context, id uint64) (*Customer, error) {
	db := txctx.From(ctx, s.db.DB)
	var customer Customer
	err := db.QueryRowContext(ctx,
		`SELECT id, phone, name, status, created_at FROM customers WHERE id = ?`, id).
		Scan(&customer.ID, &customer.Phone, &customer.Name, &customer.Status, &customer.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.NotFound("顾客不存在")
	}
	if err != nil {
		return nil, err
	}
	return &customer, nil
}

func (s *Service) findCustomerByPhone(ctx context.Context, phone string) (*Customer, error) {
	db := txctx.From(ctx, s.db.DB)
	var customer Customer
	err := db.QueryRowContext(ctx,
		`SELECT id, phone, name, status, created_at FROM customers WHERE phone = ?`, phone).
		Scan(&customer.ID, &customer.Phone, &customer.Name, &customer.Status, &customer.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &customer, nil
}

func (s *Service) findByUsername(ctx context.Context, username string) (*AdminUser, error) {
	db := txctx.From(ctx, s.db.DB)
	row := db.QueryRowContext(ctx,
		`SELECT id, merchant_id, username, password_hash, role, name, phone, status, created_at
		 FROM admin_users WHERE username = ?`, username)
	return scanAdminUser(row)
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanAdminUser(row rowScanner) (*AdminUser, error) {
	var user AdminUser
	var merchantID sql.NullInt64
	if err := row.Scan(
		&user.ID, &merchantID, &user.Username, &user.PasswordHash,
		&user.Role, &user.Name, &user.Phone, &user.Status, &user.CreatedAt,
	); err != nil {
		return nil, err
	}
	if merchantID.Valid {
		v := uint64(merchantID.Int64)
		user.MerchantID = &v
	}
	return &user, nil
}
