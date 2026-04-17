package service

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"

	"github.com/afidyoga/go-restapi-boilerplate/internal/domain"
)

// ── DTOs ───────────────────────────────────────────────────────────────────

type RegisterInput struct {
	Name     string `json:"name"     validate:"required,min=2,max=100"`
	Email    string `json:"email"    validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

type LoginInput struct {
	Email    string `json:"email"    validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type RefreshInput struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// ── Interface ──────────────────────────────────────────────────────────────

//go:generate mockgen -destination=../../tests/mocks/auth_service_mock.go -package=mocks . AuthService
type AuthService interface {
	Register(ctx context.Context, in RegisterInput) (*domain.User, error)
	Login(ctx context.Context, in LoginInput) (*domain.TokenPair, error)
	Refresh(ctx context.Context, in RefreshInput) (*domain.TokenPair, error)
	Logout(ctx context.Context, userID uuid.UUID) error
	ValidateAccessToken(tokenStr string) (*domain.Claims, error)
}

// ── Implementation ─────────────────────────────────────────────────────────

type authService struct {
	userRepo domain.UserRepository
	redis    *redis.Client
	deps     Deps
}

func NewAuthService(d Deps) AuthService {
	return &authService{userRepo: d.Repos.Users, redis: d.Redis, deps: d}
}

func (s *authService) Register(ctx context.Context, in RegisterInput) (*domain.User, error) {
	exists, err := s.userRepo.ExistsByEmail(ctx, in.Email)
	if err != nil {
		return nil, fmt.Errorf("check email: %w", err)
	}
	if exists {
		return nil, domain.ErrConflict
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user := &domain.User{
		ID:           uuid.New(),
		Name:         in.Name,
		Email:        in.Email,
		PasswordHash: string(hash),
		Role:         domain.RoleUser,
		IsActive:     true,
	}
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}
	return user, nil
}

func (s *authService) Login(ctx context.Context, in LoginInput) (*domain.TokenPair, error) {
	user, err := s.userRepo.GetByEmail(ctx, in.Email)
	if err != nil {
		return nil, domain.ErrInvalidCredentials
	}
	if !user.IsActive {
		return nil, domain.ErrForbidden
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.Password)); err != nil {
		return nil, domain.ErrInvalidCredentials
	}
	return s.generateTokenPair(ctx, user)
}

func (s *authService) Refresh(ctx context.Context, in RefreshInput) (*domain.TokenPair, error) {
	claims, err := s.parseToken(in.RefreshToken, s.deps.Config.JWT.RefreshSecret)
	if err != nil {
		return nil, domain.ErrTokenInvalid
	}

	// Check blacklist
	key := s.blacklistKey(claims.UserID)
	if val, _ := s.redis.Get(ctx, key).Result(); val != "" {
		return nil, domain.ErrTokenInvalid
	}

	user, err := s.userRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, domain.ErrUnauthorized
	}
	return s.generateTokenPair(ctx, user)
}

func (s *authService) Logout(ctx context.Context, userID uuid.UUID) error {
	key := s.blacklistKey(userID)
	expiry := s.deps.Config.JWT.RefreshTokenExpiry
	return s.redis.Set(ctx, key, "1", expiry).Err()
}

func (s *authService) ValidateAccessToken(tokenStr string) (*domain.Claims, error) {
	return s.parseToken(tokenStr, s.deps.Config.JWT.AccessSecret)
}

// ── helpers ────────────────────────────────────────────────────────────────

type jwtClaims struct {
	jwt.RegisteredClaims
	UserID uuid.UUID   `json:"user_id"`
	Email  string      `json:"email"`
	Role   domain.Role `json:"role"`
}

func (s *authService) generateTokenPair(ctx context.Context, u *domain.User) (*domain.TokenPair, error) {
	now := time.Now()

	// Access token
	atClaims := &jwtClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   u.ID.String(),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.deps.Config.JWT.AccessTokenExpiry)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
		UserID: u.ID,
		Email:  u.Email,
		Role:   u.Role,
	}
	at, err := jwt.NewWithClaims(jwt.SigningMethodHS256, atClaims).
		SignedString([]byte(s.deps.Config.JWT.AccessSecret))
	if err != nil {
		return nil, err
	}

	// Refresh token
	rtClaims := &jwtClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   u.ID.String(),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.deps.Config.JWT.RefreshTokenExpiry)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
		UserID: u.ID,
		Email:  u.Email,
		Role:   u.Role,
	}
	rt, err := jwt.NewWithClaims(jwt.SigningMethodHS256, rtClaims).
		SignedString([]byte(s.deps.Config.JWT.RefreshSecret))
	if err != nil {
		return nil, err
	}

	// Cache user info for quick validation
	_ = s.redis.Set(ctx,
		fmt.Sprintf("user:session:%s", u.ID),
		u.Email,
		s.deps.Config.JWT.AccessTokenExpiry,
	).Err()

	return &domain.TokenPair{AccessToken: at, RefreshToken: rt}, nil
}

func (s *authService) parseToken(tokenStr, secret string) (*domain.Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &jwtClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil {
		if jwt.HasErrorCode(err, jwt.TokenExpired) {
			return nil, domain.ErrTokenExpired
		}
		return nil, domain.ErrTokenInvalid
	}
	c, ok := token.Claims.(*jwtClaims)
	if !ok || !token.Valid {
		return nil, domain.ErrTokenInvalid
	}
	return &domain.Claims{UserID: c.UserID, Email: c.Email, Role: c.Role}, nil
}

func (s *authService) blacklistKey(userID uuid.UUID) string {
	return fmt.Sprintf("auth:blacklist:%s", userID)
}
