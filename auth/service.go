package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
	"sms-app/models"
	"sms-app/redis"
)

type Service struct {
	db          *pgxpool.Pool
	jwtManager  *JWTManager
	redisClient *redis.Client
	logger      *zap.Logger
}

func NewService(db *pgxpool.Pool, jwtManager *JWTManager, redisClient *redis.Client, logger *zap.Logger) *Service {
	return &Service{
		db:          db,
		jwtManager:  jwtManager,
		redisClient: redisClient,
		logger:      logger,
	}
}

func (s *Service) Register(ctx context.Context, req models.UserRegistrationRequest) (*models.UserResponse, error) {
	// Check if username already exists
	exists, err := s.userExists(ctx, req.Username, req.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to check user existence: %w", err)
	}
	if exists {
		return nil, errors.New("username or email already exists")
	}

	// Hash password
	hashedPassword, err := HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create user
	user := &models.User{
		ID:        uuid.New(),
		Username:  req.Username,
		Email:     req.Email,
		Password:  hashedPassword,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Save to database
	if err := s.saveUser(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to save user: %w", err)
	}

	s.logger.Info("User registered successfully", zap.String("username", user.Username))

	return s.userToResponse(user), nil
}

func (s *Service) Login(ctx context.Context, req models.UserLoginRequest) (*models.LoginResponse, error) {
	// Get user by username
	user, err := s.getUserByUsername(ctx, req.Username)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("invalid credentials")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// Check password
	if !CheckPasswordHash(req.Password, user.Password) {
		return nil, errors.New("invalid credentials")
	}

	// Check if user is active
	if !user.IsActive {
		return nil, errors.New("account is deactivated")
	}

	// Generate JWT token
	token, err := s.jwtManager.GenerateToken(user.ID, user.Username)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	// Cache user session
	if err := s.cacheUserSession(ctx, user.ID, token); err != nil {
		s.logger.Warn("Failed to cache user session", zap.Error(err))
	}

	s.logger.Info("User logged in successfully", zap.String("username", user.Username))

	return &models.LoginResponse{
		User:  *s.userToResponse(user),
		Token: token,
	}, nil
}

func (s *Service) ValidateToken(ctx context.Context, token string) (*Claims, error) {
	// Validate JWT token
	claims, err := s.jwtManager.ValidateToken(token)
	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	// Check if session exists in cache
	exists, err := s.redisClient.Exists(ctx, fmt.Sprintf("session:%s", claims.UserID.String()))
	if err != nil {
		s.logger.Warn("Failed to check session cache", zap.Error(err))
	} else if !exists {
		return nil, errors.New("session expired")
	}

	return claims, nil
}

func (s *Service) Logout(ctx context.Context, userID uuid.UUID) error {
	// Remove session from cache
	if err := s.redisClient.Del(ctx, fmt.Sprintf("session:%s", userID.String())); err != nil {
		s.logger.Warn("Failed to remove session from cache", zap.Error(err))
	}

	s.logger.Info("User logged out", zap.String("user_id", userID.String()))
	return nil
}

func (s *Service) userExists(ctx context.Context, username, email string) (bool, error) {
	query := "SELECT COUNT(*) FROM users WHERE username = $1 OR email = $2"
	var count int
	err := s.db.QueryRow(ctx, query, username, email).Scan(&count)
	return count > 0, err
}

func (s *Service) getUserByUsername(ctx context.Context, username string) (*models.User, error) {
	query := `
		SELECT id, username, email, password, is_active, created_at, updated_at
		FROM users WHERE username = $1
	`
	
	var user models.User
	err := s.db.QueryRow(ctx, query, username).Scan(
		&user.ID, &user.Username, &user.Email, &user.Password,
		&user.IsActive, &user.CreatedAt, &user.UpdatedAt,
	)
	
	if err != nil {
		return nil, err
	}
	
	return &user, nil
}

func (s *Service) saveUser(ctx context.Context, user *models.User) error {
	query := `
		INSERT INTO users (id, username, email, password, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := s.db.Exec(ctx, query,
		user.ID, user.Username, user.Email, user.Password,
		user.IsActive, user.CreatedAt, user.UpdatedAt,
	)
	return err
}

func (s *Service) cacheUserSession(ctx context.Context, userID uuid.UUID, token string) error {
	key := fmt.Sprintf("session:%s", userID.String())
	return s.redisClient.Set(ctx, key, token, 24*time.Hour)
}

func (s *Service) userToResponse(user *models.User) *models.UserResponse {
	return &models.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		IsActive:  user.IsActive,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}
