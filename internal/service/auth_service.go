package service

import (
	"errors"
	"time"

	"github.com/arjunsingh/auth-service/internal/model"
	"github.com/arjunsingh/auth-service/internal/repository"
	jwtpkg "github.com/arjunsingh/auth-service/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
)

// AuthService contains business logic for authentication.
type AuthService struct {
	Repo       *repository.RedisRepository // redis repository
	JWTSecret  string                      // secret for signing
	AccessTTL  time.Duration               // access token ttl
	RefreshTTL time.Duration               // refresh token ttl
	// In real app, you'd have userrepo to fetch users from DB or remote onboarding service.
	users map[string]*model.User // simple in-memory user store for demo
}

// NewAuthService initializes the service with sample user(s).
func NewAuthService(repo *repository.RedisRepository, secret string, accessTTL, refreshTTL time.Duration) *AuthService {
	svc := &AuthService{
		Repo:       repo,
		JWTSecret:  secret,
		AccessTTL:  accessTTL,
		RefreshTTL: refreshTTL,
		users:      make(map[string]*model.User),
	}

	// Create a demo user for onboarding/testing: Arjun Singh
	// Password: "password123" (hashed)
	hashed, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	svc.users["arjun@example.com"] = &model.User{
		ID:       "user-1001",
		Email:    "arjun@example.com",
		Password: string(hashed),
		Role:     "ADMIN",
	}

	// Another demo user: Suraj
	hashed2, _ := bcrypt.GenerateFromPassword([]byte("surajpass"), bcrypt.DefaultCost)
	svc.users["suraj@example.com"] = &model.User{
		ID:       "user-1002",
		Email:    "suraj@example.com",
		Password: string(hashed2),
		Role:     "USER",
	}

	return svc
}

// Authenticate verifies user credentials and issues tokens.
func (s *AuthService) Authenticate(email, password string) (accessToken, refreshToken string, err error) {
	// find user by email in local store
	user, ok := s.users[email]
	if !ok {
		return "", "", errors.New("invalid credentials")
	}

	// compare hashed password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", "", errors.New("invalid credentials")
	}

	// generate access token
	at, err := jwtpkg.GenerateAccessToken(s.JWTSecret, user.ID, user.Email, user.Role, s.AccessTTL)
	if err != nil {
		return "", "", err
	}

	// generate refresh token
	rt, err := jwtpkg.GenerateRefreshToken(s.JWTSecret, user.ID, s.RefreshTTL)
	if err != nil {
		return "", "", err
	}

	// save refresh token in redis
	if err := s.Repo.SaveRefreshToken(rt, user.ID, s.RefreshTTL); err != nil {
		return "", "", err
	}

	return at, rt, nil
}

// RefreshTokens validates refresh token and issues new tokens (rotation).
func (s *AuthService) RefreshTokens(oldRefreshToken string) (newAccessToken, newRefreshToken string, err error) {
	// parse refresh token
	userID, err := jwtpkg.ParseRefreshToken(s.JWTSecret, oldRefreshToken)
	if err != nil {
		return "", "", errors.New("invalid refresh token")
	}

	// check if token exists in redis
	owner, err := s.Repo.GetRefreshTokenOwner(oldRefreshToken)
	if err != nil {
		return "", "", errors.New("refresh token not found or expired")
	}
	if owner != userID {
		return "", "", errors.New("refresh token owner mismatch")
	}

	// find user by userID (search in map)
	var user *model.User
	for _, u := range s.users {
		if u.ID == userID {
			user = u
			break
		}
	}
	if user == nil {
		return "", "", errors.New("user not found")
	}

	// rotate: delete old refresh token
	_ = s.Repo.DeleteRefreshToken(oldRefreshToken)

	// create new tokens
	at, err := jwtpkg.GenerateAccessToken(s.JWTSecret, user.ID, user.Email, user.Role, s.AccessTTL)
	if err != nil {
		return "", "", err
	}
	rt, err := jwtpkg.GenerateRefreshToken(s.JWTSecret, user.ID, s.RefreshTTL)
	if err != nil {
		return "", "", err
	}

	// save new refresh token
	if err := s.Repo.SaveRefreshToken(rt, user.ID, s.RefreshTTL); err != nil {
		return "", "", err
	}

	return at, rt, nil
}

// Logout removes refresh token and optionally blacklist access token.
func (s *AuthService) Logout(refreshToken, accessToken string) error {
	// delete the refresh token from redis (safe even if not present)
	_ = s.Repo.DeleteRefreshToken(refreshToken)

	// blacklist access token until it expires (optional)
	// parse access token to extract expiry
	claims, err := jwtpkg.ParseAccessToken(s.JWTSecret, accessToken)
	if err == nil && claims.ExpiresAt != nil {
		ttl := time.Until(claims.ExpiresAt.Time)
		// store blacklist marker
		_ = s.Repo.BlacklistAccessToken(accessToken, ttl)
	}

	return nil
}
