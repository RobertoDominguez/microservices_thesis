package auth

import (
	"errors"
	"strconv"
	"sync"
	"time"

	"ecommerce-monolith/internal/config"
	"ecommerce-monolith/internal/models"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type Service struct {
	db  *gorm.DB
	cfg config.Config

	revokedTokens map[string]time.Time
	mutex         sync.RWMutex
}

func NewService(db *gorm.DB, cfg config.Config) *Service {
	return &Service{
		db:            db,
		cfg:           cfg,
		revokedTokens: make(map[string]time.Time),
	}
}

type RegisterInput struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Role     string `json:"role"`
}

type LoginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type AuthResponse struct {
	Token string      `json:"token"`
	User  models.User `json:"user"`
}

type Claims struct {
	UserID uint   `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

func (s *Service) Register(input RegisterInput) (*AuthResponse, error) {
	var existingUser models.User

	err := s.db.Where("email = ?", input.Email).First(&existingUser).Error
	if err == nil {
		return nil, errors.New("email already registered")
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	role := input.Role
	if role == "" {
		role = "customer"
	}

	if role != "customer" && role != "seller" {
		return nil, errors.New("invalid role")
	}

	user := models.User{
		Name:     input.Name,
		Email:    input.Email,
		Password: string(hashedPassword),
		Role:     role,
	}

	if err := s.db.Create(&user).Error; err != nil {
		return nil, err
	}

	token, err := s.generateToken(user)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		Token: token,
		User:  user,
	}, nil
}

func (s *Service) Login(input LoginInput) (*AuthResponse, error) {
	var user models.User

	if err := s.db.Where("email = ?", input.Email).First(&user).Error; err != nil {
		return nil, errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		return nil, errors.New("invalid credentials")
	}

	token, err := s.generateToken(user)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		Token: token,
		User:  user,
	}, nil
}

func (s *Service) Logout(tokenString string, claims *Claims) {
	expiration := time.Now().Add(24 * time.Hour)

	if claims != nil && claims.ExpiresAt != nil {
		expiration = claims.ExpiresAt.Time
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.revokedTokens[tokenString] = expiration
}

func (s *Service) IsTokenRevoked(tokenString string) bool {
	s.mutex.RLock()
	expiration, exists := s.revokedTokens[tokenString]
	s.mutex.RUnlock()

	if !exists {
		return false
	}

	if time.Now().After(expiration) {
		s.mutex.Lock()
		delete(s.revokedTokens, tokenString)
		s.mutex.Unlock()

		return false
	}

	return true
}

func (s *Service) GetUserByID(userID uint) (*models.User, error) {
	var user models.User

	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *Service) generateToken(user models.User) (string, error) {
	expiresHours, err := strconv.Atoi(s.cfg.JWTExpiresHours)
	if err != nil {
		expiresHours = 24
	}

	claims := Claims{
		UserID: user.ID,
		Email:  user.Email,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(expiresHours) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   strconv.Itoa(int(user.ID)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte(s.cfg.JWTSecret))
}

func (s *Service) ParseToken(tokenString string) (*Claims, error) {
	if s.IsTokenRevoked(tokenString) {
		return nil, errors.New("token revoked")
	}

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.cfg.JWTSecret), nil
	})

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}