package db

import (
	"context"
	"fmt"
	"time"

	"github.com/MikeCHOKKI/nexusflow/shared/go/telemetry"
	"github.com/redis/go-redis/v9"
)

// RedisClient encapsule le client Redis pour la blacklist des tokens.
type RedisClient struct {
	client *redis.Client
}

const redisTimeout = 300 * time.Millisecond

// NewRedisClient prépare le client Redis sans se connecter : le service démarre
// et fonctionne même si Redis est absent.
func NewRedisClient(redisURL string) (*RedisClient, error) {
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("parse redis url: %w", err)
	}

	// Délais courts : chaque requête authentifiée passe par ici, même Redis coupé.
	opts.DialTimeout = redisTimeout
	opts.ReadTimeout = redisTimeout
	opts.WriteTimeout = redisTimeout
	opts.PoolTimeout = redisTimeout
	opts.MaxRetries = -1   // aucun nouvel essai
	opts.DialerRetries = 1 // une seule tentative de connexion, 5 par défaut
	redis.SetLogger(telemetry.LibraryLogger{})
	return &RedisClient{client: redis.NewClient(opts)}, nil
}

// Close ferme la connexion Redis.
func (r *RedisClient) Close() error {
	return r.client.Close()
}

// Ping vérifie que Redis répond.
func (r *RedisClient) Ping(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}

// SetToken ajoute un token à la blacklist (durée de vie: expiration du token).
func (r *RedisClient) BlacklistToken(ctx context.Context, token string, ttl time.Duration) error {
	return r.client.Set(ctx, "blacklist:"+token, true, ttl).Err()
}

// IsTokenBlacklisted vérifie si un token est dans la blacklist.
func (r *RedisClient) IsTokenBlacklisted(ctx context.Context, token string) (bool, error) {
	exists, err := r.client.Exists(ctx, "blacklist:"+token).Result()
	if err != nil {
		return false, err
	}
	return exists > 0, nil
}
