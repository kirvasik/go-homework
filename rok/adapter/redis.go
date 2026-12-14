package adapter

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	indexPrefix = "movies:index:"
	cachePrefix = "movies:cache:"
	cacheTTL    = 3600 * time.Second
)

type RedisStorage struct {
	client *redis.Client
}

func NewRedisStorage(client *redis.Client) *RedisStorage {
	return &RedisStorage{
		client: client,
	}
}

func indexKey(word string) string {
	return indexPrefix + word
}

func cacheKey(query string) string {
	hash := sha256.Sum256([]byte(query))
	return fmt.Sprintf("%s%x", cachePrefix, hash)
}

func (r *RedisStorage) AddToIndex(
	ctx context.Context,
	word string,
	id int,
) error {
	return r.client.SAdd(
		ctx,
		indexKey(word),
		id,
	).Err()
}

func (r *RedisStorage) FindIDs(
	ctx context.Context,
	words []string,
) ([]int, error) {
	ids := make([]int, 0)

	if len(words) == 0 {
		return ids, nil
	}

	keys := make([]string, 0, len(words))

	for _, word := range words {
		keys = append(keys, indexKey(word))
	}

	values, err := r.client.SInter(ctx, keys...).Result()
	if err != nil {
		return nil, err
	}

	for _, value := range values {
		id, err := strconv.Atoi(value)
		if err != nil {
			return nil, fmt.Errorf(
				"invalid movie id in redis: %w", err,
			)
		}

		ids = append(ids, id)
	}

	return ids, nil
}

func (r *RedisStorage) GetCached(
	ctx context.Context,
	query string,
) ([]byte, bool, error) {
	data, err := r.client.Get(
		ctx,
		cacheKey(query),
	).Bytes()

	if errors.Is(err, redis.Nil) {
		return nil, false, nil
	}

	if err != nil {
		return nil, false, err
	}

	return data, true, nil
}

func (r *RedisStorage) SetCached(
	ctx context.Context,
	query string,
	data []byte,
) error {
	return r.client.Set(
		ctx,
		cacheKey(query),
		data,
		cacheTTL,
	).Err()
}

func (r *RedisStorage) Reset(ctx context.Context) error {
	if err := r.deleteByPrefix(ctx, cachePrefix); err != nil {
		return err
	}

	return r.deleteByPrefix(ctx, indexPrefix)
}

func (r *RedisStorage) deleteByPrefix(
	ctx context.Context,
	prefix string,
) error {
	for {
		var cursor uint64
		deleted := false

		for {
			keys, next, err := r.client.Scan(
				ctx,
				cursor,
				prefix+"*",
				500,
			).Result()

			if err != nil {
				return err
			}

			if len(keys) > 0 {
				if err := r.client.Del(ctx, keys...).Err(); err != nil {
					return err
				}

				deleted = true
			}

			cursor = next

			if cursor == 0 {
				break
			}
		}

		if !deleted {
			return nil
		}
	}
}
