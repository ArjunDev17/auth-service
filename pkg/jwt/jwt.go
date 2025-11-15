package jwtpkg

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims defines custom claims we put inside access & refresh tokens.
type Claims struct {
	UserID string `json:"sub"`   // subject - user id
	Email  string `json:"email"` // user email
	Role   string `json:"role"`  // user role
	jwt.RegisteredClaims
}

// GenerateAccessToken creates an access token signed with HS256.
func GenerateAccessToken(secret string, userID, email, role string, ttl time.Duration) (string, error) {
	// create registered claims with expiry and issued at
	now := time.Now().UTC()
	claims := &Claims{
		UserID: userID,
		Email:  email,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "auth-service",
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}

	// create token with claims
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// sign token string
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", err
	}
	return signed, nil
}

// GenerateRefreshToken creates a refresh token; we keep fewer claims.
func GenerateRefreshToken(secret string, userID string, ttl time.Duration) (string, error) {
	now := time.Now().UTC()
	claims := &jwt.RegisteredClaims{
		Issuer:    "auth-service",
		Subject:   userID,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", err
	}
	return signed, nil
}

// ParseAccessToken validates token and returns claims.
func ParseAccessToken(secret, tokenString string) (*Claims, error) {
	claims := &Claims{}
	// parse with keyfunc
	_, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		// ensure HS256
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	}, jwt.WithLeeway(2*time.Second))
	if err != nil {
		return nil, err
	}
	return claims, nil
}

// ParseRefreshToken validates refresh token and returns subject (userID).
func ParseRefreshToken(secret, tokenString string) (string, error) {
	claims := &jwt.RegisteredClaims{}
	_, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	}, jwt.WithLeeway(2*time.Second))
	if err != nil {
		return "", err
	}
	// return subject which we set as userID
	return claims.Subject, nil
}
