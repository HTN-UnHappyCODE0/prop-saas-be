package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/HTN-UnHappyCODE0/prop-saas-be/internal/config"
	"github.com/HTN-UnHappyCODE0/prop-saas-be/internal/utils"
	"github.com/HTN-UnHappyCODE0/prop-saas-be/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AuthService struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
	cfg     *config.Config
}

func NewAuthService(pool *pgxpool.Pool, cfg *config.Config) *AuthService {
	return &AuthService{
		pool:    pool,
		queries: sqlc.New(pool),
		cfg:     cfg,
	}
}

// Request & Response DTOs
type RegisterInput struct {
	CompanyName string `json:"company_name"`
	FullName    string `json:"full_name"`
	Email       string `json:"email"`
	Password    string `json:"password"`
	Phone       string `json:"phone"`
}

type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type UserInfo struct {
	ID        string `json:"id"`
	TenantID  string `json:"tenant_id"`
	Email     string `json:"email"`
	FullName  string `json:"full_name"`
	Phone     string `json:"phone"`
	Role      string `json:"role"`
	CreatedAt string `json:"created_at"`
}

type TenantInfo struct {
	ID               string `json:"id"`
	CompanyName      string `json:"company_name"`
	SubscriptionPlan string `json:"subscription_plan"`
}

type AuthResult struct {
	Token  string     `json:"token"`
	User   UserInfo   `json:"user"`
	Tenant TenantInfo `json:"tenant"`
}

type UserProfileResult struct {
	User   UserInfo   `json:"user"`
	Tenant TenantInfo `json:"tenant"`
}

// Register xử lý đăng ký Tenant mới + tài khoản Owner trong 1 Database Transaction
func (s *AuthService) Register(ctx context.Context, input RegisterInput) (*AuthResult, error) {
	// 1. Kiểm tra email đã tồn tại hay chưa
	existingUser, err := s.queries.GetUserByEmail(ctx, input.Email)
	if err == nil && existingUser.Email != "" {
		return nil, errors.New("email already registered")
	}

	// 2. Bắt đầu Database Transaction
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to start transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	qtx := s.queries.WithTx(tx)

	// 3. Tạo Tenant mới
	tenant, err := qtx.CreateTenant(ctx, sqlc.CreateTenantParams{
		CompanyName:      input.CompanyName,
		SubscriptionPlan: utils.StringToText("basic"),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create tenant: %w", err)
	}

	// 4. Hash mật khẩu bằng Bcrypt
	hashedPassword, err := utils.HashPassword(input.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// 5. Tạo tài khoản User đầu tiên với vai trò 'owner'
	user, err := qtx.CreateUser(ctx, sqlc.CreateUserParams{
		TenantID:     tenant.ID,
		Email:        input.Email,
		PasswordHash: hashedPassword,
		FullName:     input.FullName,
		Phone:        utils.StringToText(input.Phone),
		Role:         utils.StringToText("owner"),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create owner user: %w", err)
	}

	// 6. Commit transaction để lưu vĩnh viễn dữ liệu
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	// 7. Sinh chuỗi JWT Token
	userIDStr := utils.UUIDToString(user.ID)
	tenantIDStr := utils.UUIDToString(tenant.ID)
	roleStr := user.Role.String

	token, err := utils.GenerateToken(userIDStr, tenantIDStr, roleStr, s.cfg.JWTSecret, s.cfg.JWTExpireHours)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	return &AuthResult{
		Token: token,
		User: UserInfo{
			ID:        userIDStr,
			TenantID:  tenantIDStr,
			Email:     user.Email,
			FullName:  user.FullName,
			Phone:     user.Phone.String,
			Role:      roleStr,
			CreatedAt: user.CreatedAt.Time.String(),
		},
		Tenant: TenantInfo{
			ID:               tenantIDStr,
			CompanyName:      tenant.CompanyName,
			SubscriptionPlan: tenant.SubscriptionPlan.String,
		},
	}, nil
}

// Login xử lý đăng nhập và sinh JWT token
func (s *AuthService) Login(ctx context.Context, input LoginInput) (*AuthResult, error) {
	// 1. Tìm user theo email
	user, err := s.queries.GetUserByEmail(ctx, input.Email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("invalid email or password")
		}
		return nil, fmt.Errorf("database query error: %w", err)
	}

	// 2. Kiểm tra mật khẩu
	if !utils.CheckPasswordHash(input.Password, user.PasswordHash) {
		return nil, errors.New("invalid email or password")
	}

	// 3. Lấy thông tin Tenant
	tenant, err := s.queries.GetTenantByID(ctx, user.TenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant info: %w", err)
	}

	// 4. Sinh JWT Token
	userIDStr := utils.UUIDToString(user.ID)
	tenantIDStr := utils.UUIDToString(tenant.ID)
	roleStr := user.Role.String

	token, err := utils.GenerateToken(userIDStr, tenantIDStr, roleStr, s.cfg.JWTSecret, s.cfg.JWTExpireHours)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	return &AuthResult{
		Token: token,
		User: UserInfo{
			ID:        userIDStr,
			TenantID:  tenantIDStr,
			Email:     user.Email,
			FullName:  user.FullName,
			Phone:     user.Phone.String,
			Role:      roleStr,
			CreatedAt: user.CreatedAt.Time.String(),
		},
		Tenant: TenantInfo{
			ID:               tenantIDStr,
			CompanyName:      tenant.CompanyName,
			SubscriptionPlan: tenant.SubscriptionPlan.String,
		},
	}, nil
}

// GetMe lấy thông tin chi tiết user và tenant hiện tại
func (s *AuthService) GetMe(ctx context.Context, userIDStr, tenantIDStr string) (*UserProfileResult, error) {
	userUUID, err := utils.StringToUUID(userIDStr)
	if err != nil {
		return nil, errors.New("invalid user id format")
	}

	tenantUUID, err := utils.StringToUUID(tenantIDStr)
	if err != nil {
		return nil, errors.New("invalid tenant id format")
	}

	user, err := s.queries.GetUserByID(ctx, sqlc.GetUserByIDParams{
		ID:       userUUID,
		TenantID: tenantUUID,
	})
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	tenant, err := s.queries.GetTenantByID(ctx, tenantUUID)
	if err != nil {
		return nil, fmt.Errorf("tenant not found: %w", err)
	}

	return &UserProfileResult{
		User: UserInfo{
			ID:        userIDStr,
			TenantID:  tenantIDStr,
			Email:     user.Email,
			FullName:  user.FullName,
			Phone:     user.Phone.String,
			Role:      user.Role.String,
			CreatedAt: user.CreatedAt.Time.String(),
		},
		Tenant: TenantInfo{
			ID:               tenantIDStr,
			CompanyName:      tenant.CompanyName,
			SubscriptionPlan: tenant.SubscriptionPlan.String,
		},
	}, nil
}
