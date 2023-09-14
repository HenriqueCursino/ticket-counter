package support

import (
	"context"
	"errors"
	"github.com/go-redsync/redsync/v4"
	goredis2 "github.com/go-redsync/redsync/v4/redis/goredis/v9"
	"github.com/redis/go-redis/v9"
	"math"
	"time"
)

type redisClusterClientWrapper struct {
	client *redis.ClusterClient
	ctx    context.Context
	rs     *redsync.Redsync
}

func (c *redisClusterClientWrapper) SetKey(key, field string, value interface{}) (bool, error) {
	return c.client.HMSet(c.ctx, key, field, value).Result()
}

func (c *redisClusterClientWrapper) HGetAll(key string) (map[string]string, error) {
	return c.client.HGetAll(c.ctx, key).Result()
}

func (c *redisClusterClientWrapper) HSet(key string, model interface{}) error {
	_, err := c.client.MSet(c.ctx, key, model).Result()
	return err
}

func (c *redisClusterClientWrapper) Delete(key string) error {
	_, err := c.client.Del(c.ctx, key).Result()

	return err
}

func (c *redisClusterClientWrapper) Get(key string) (string, error) {
	return c.client.Get(c.ctx, key).Result()
}

func (c *redisClusterClientWrapper) HMValues(key string, model interface{}) error {

	err := c.client.HGetAll(c.ctx, key).Scan(model)
	if err != nil {
		return err
	}

	return nil
}

func (c *redisClusterClientWrapper) Toggle(key, field string, value bool) error {
	if val, err := c.client.HExists(c.ctx, key, field).Result(); err == nil && val {
		_, err := c.client.HSet(c.ctx, key, field, value).Result()
		if err != nil {
			return err
		}
		return nil
	} else {
		return err
	}
}

func (c *redisClusterClientWrapper) Incr(key, field string, delta int64) int64 {

	result, err := c.client.HIncrBy(c.ctx, key, field, delta).Result()
	if err != nil {
		return math.MaxInt64
	}

	return result
}

func (c *redisClusterClientWrapper) HMGet(key, field string) (interface{}, error) {
	t, r := c.client.HMGet(c.ctx, key, field).Result()
	if r != nil {
		return nil, r
	}
	if len(t) > 0 {
		return t[0], nil
	} else {
		return nil, errors.New("key/field pair not found")
	}

}

func FromRedisClusterClient(client *redis.ClusterClient) RedisClient {
	return &redisClusterClientWrapper{
		client: client,
		ctx:    context.Background(),
		rs:     redsync.New(goredis2.NewPool(client)),
	}
}

func FromRedisClusterClientWithContext(ctx context.Context, client *redis.ClusterClient) RedisClient {
	return &redisClusterClientWrapper{
		client: client,
		ctx:    ctx,
		rs:     redsync.New(goredis2.NewPool(client)),
	}
}

func (c *redisClusterClientWrapper) SetNX(key string, value interface{}, expiration time.Duration) (bool, error) {
	return c.client.SetNX(c.ctx, key, value, expiration).Result()
}

func (c *redisClusterClientWrapper) SScan(key string, cursor uint64, match string, count int64) ([]string, uint64, error) {
	return c.client.SScan(c.ctx, key, cursor, match, count).Result()
}

func (c *redisClusterClientWrapper) Mutex(key string) *redsync.Mutex {

	return c.rs.NewMutex(key, redsync.WithExpiry(30*time.Millisecond), redsync.WithRetryDelay(35*time.Millisecond), redsync.WithTries(10))

}

func (c *redisClusterClientWrapper) HGet(key string, field string) (string, error) {
	return c.client.HGet(c.ctx, key, field).Result()
}

func (c *redisClusterClientWrapper) HMSet(key string, fields map[string]interface{}) error {

	_, err := c.client.HSet(c.ctx, key, fields).Result()
	return err
}

func (c *redisClusterClientWrapper) HExists(key, field string) (bool, error) {
	i, _ := c.client.HExists(c.ctx, key, field).Result()
	return i, nil
}

func (c *redisClusterClientWrapper) SAdd(key string, members ...interface{}) {
	c.client.SAdd(c.ctx, key, members...).Result()
}

func (c *redisClusterClientWrapper) SCard(key string) int64 {
	i, _ := c.client.SCard(c.ctx, key).Result()
	return i
}

func (c *redisClusterClientWrapper) Close() error {
	return c.client.Close()
}

func (c *redisClusterClientWrapper) Exists(key string) bool {
	i, _ := c.client.Exists(c.ctx, key).Result()
	return i == RESULT_BOOL
}
