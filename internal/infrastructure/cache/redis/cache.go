package redis

import (
	"context"
	"encoding/json"
	"enliter-backend/internal/application/services"
	"errors"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

type cache struct {
	client redis.UniversalClient
}

func NewCache(client redis.UniversalClient) services.Cache {
	return &cache{
		client: client,
	}
}

func (ca *cache) buildKey(keys ...string) string {
	return strings.Join(keys, ":")
}

func (ca *cache) SetPasswordResetToken(ctx context.Context, email, token string) error {
	value := &services.PasswordResetTokenValue{
		Token: token,
	}

	data, err := json.Marshal(value)
	if err != nil {
		return err
	}

	key := ca.buildKey("password_reset_token", email)

	return ca.client.Set(ctx, key, data, 10*time.Minute).Err()
}

func (ca *cache) GetDelPasswordResetToken(
	ctx context.Context,
	email string,
) (*services.PasswordResetTokenValue, error) {
	var value services.PasswordResetTokenValue

	key := ca.buildKey("password_reset_token", email)

	data, err := ca.client.GetDel(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}

	if err := json.Unmarshal([]byte(data), &value); err != nil {
		return nil, err
	}

	return &value, nil
}
