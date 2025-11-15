package repository

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisRepository handles storing refresh tokens and blacklists.
type RedisRepository struct {
	Client *redis.Client // redis client
	Ctx    context.Context
}

// NewRedisRepository creates a new repo.
func NewRedisRepository(addr, password string, db int) *RedisRepository {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
	return &RedisRepository{
		Client: client,
		Ctx:    context.Background(),
	}
}

// SaveRefreshToken saves a refresh token keyed by token string with TTL.
func (r *RedisRepository) SaveRefreshToken(token string, userID string, ttl time.Duration) error {
	// key: refresh:<token> => value: userID
	key := "refresh:" + token
	err := r.Client.Set(r.Ctx, key, userID, ttl).Err()
	return err
}

// DeleteRefreshToken deletes refresh token from Redis.
func (r *RedisRepository) DeleteRefreshToken(token string) error {
	key := "refresh:" + token
	return r.Client.Del(r.Ctx, key).Err()
}

// GetRefreshTokenOwner returns userID for given refresh token or error.
func (r *RedisRepository) GetRefreshTokenOwner(token string) (string, error) {
	key := "refresh:" + token
	val, err := r.Client.Get(r.Ctx, key).Result()
	if err == redis.Nil {
		return "", errors.New("refresh token not found")
	}
	if err != nil {
		return "", err
	}
	return val, nil
}

// BlacklistAccessToken stores an access token in a blacklist set using TTL (optional).
func (r *RedisRepository) BlacklistAccessToken(accessToken string, ttl time.Duration) error {
	key := "blacklist:" + accessToken
	return r.Client.Set(r.Ctx, key, "1", ttl).Err()
}

// IsAccessTokenBlacklisted checks if an access token exists in blacklist.
func (r *RedisRepository) IsAccessTokenBlacklisted(accessToken string) (bool, error) {
	key := "blacklist:" + accessToken
	res, err := r.Client.Exists(r.Ctx, key).Result()
	if err != nil {
		return false, err
	}
	return res > 0, nil
}
