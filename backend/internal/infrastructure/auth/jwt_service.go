package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// JWT error definitions
var (
	ErrInvalidToken = errors.New("invalid token")
	ErrTokenExpired = errors.New("token expired")
)

// Claims represents JWT claims structure
type Claims struct {
	UserID int64  `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// JWTConfig holds JWT service configuration
type JWTConfig struct {
	Secret     string
	Issuer     string
	ExpireTime time.Duration
}

// JWTService handles JWT token operations
type JWTService struct {
	config *JWTConfig
}

// NewJWTService creates a new JWT service instance
func NewJWTService(config *JWTConfig) *JWTService {
	return &JWTService{
		config: config,
	}
}

// GenerateToken creates a new JWT token for the user
func (j *JWTService) GenerateToken(userID int64, email, role string) (string, error) {
	// 设置过期时间
	expirationTime := time.Now().Add(j.config.ExpireTime)

	// 创建Claims
	claims := &Claims{
		UserID: userID,
		Email:  email,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    j.config.Issuer,
		},
	}

	// 创建token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// 签名token
	tokenString, err := token.SignedString([]byte(j.config.Secret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// ValidateToken validates and parses JWT token
// 设计理由：返回Claims而不是原始token，方便业务层使用
func (j *JWTService) ValidateToken(tokenString string) (*Claims, error) {
	// 解析token
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// 验证签名方法
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return []byte(j.config.Secret), nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		}
		return nil, ErrInvalidToken
	}

	// 验证token是否有效
	if !token.Valid {
		return nil, ErrInvalidToken
	}

	// 提取claims
	claims, ok := token.Claims.(*Claims)
	if !ok {
		return nil, ErrInvalidToken
	}

	return claims, nil
}

// RefreshToken refreshes an existing JWT token
// 设计理由：为将来的token刷新功能预留接口
func (j *JWTService) RefreshToken(claims *Claims) (string, error) {
	// 重新设置过期时间
	claims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(j.config.ExpireTime))
	claims.IssuedAt = jwt.NewNumericDate(time.Now())

	// 创建新token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// 签名token
	tokenString, err := token.SignedString([]byte(j.config.Secret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
