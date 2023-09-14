package support

import (
	"context"
	"errors"
	"github.com/go-redsync/redsync/v4"
	"github.com/go-redsync/redsync/v4/redis/goredis/v9"
	"github.com/redis/go-redis/v9"
	"log"
	"math"
	"time"
)

func (c *redisClientWrapper) Mutex(key string) *redsync.Mutex {
	log.Printf("trying to get mutex for key %s", key)

	log.Printf("mutex does not exists: creating for key %s", key)
	return c.rs.NewMutex(key, redsync.WithExpiry(200*time.Millisecond), redsync.WithRetryDelay(350*time.Millisecond), redsync.WithTries(10), redsync.WithValue(key))

}

func (c *redisClientWrapper) HMGet(key, field string) (interface{}, error) {
	t, r := c.client.HMGet(c.ctx, key, field).Result()
	if r != nil {
		return nil, r
	}
	if len(t) > 0 {
		return t[0], r
	} else {
		return nil, errors.New("field not found")
	}
}

func (c *redisClientWrapper) SScan(key string, cursor uint64, match string, count int64) ([]string, uint64, error) {

	return c.client.SScan(c.ctx, key, cursor, match, count).Result()
}

func (c *redisClientWrapper) HGet(key string, field string) (string, error) {
	return c.client.HGet(c.ctx, key, field).Result()
}

func FromRedisClientWithContext(ctx context.Context, client *redis.Client) RedisClient {
	return &redisClientWrapper{
		client: client,
		ctx:    ctx,
	}
}

func FromRedisClient(client *redis.Client) RedisClient {
	return &redisClientWrapper{
		client: client,
		ctx:    context.Background(),
		rs:     redsync.New(goredis.NewPool(client)),
	}
}
func (c *redisClientWrapper) HMSet(key string, fields map[string]interface{}) error {
	_, err := c.client.HSet(c.ctx, key, fields).Result()
	return err
}

func (c *redisClientWrapper) HExists(key, field string) (bool, error) {
	i, err := c.client.HExists(c.ctx, key, field).Result()
	return i, err
}

func (c *redisClientWrapper) SAdd(key string, members ...interface{}) {
	c.client.SAdd(c.ctx, key, members...)
}

func (c *redisClientWrapper) SCard(key string) int64 {
	i, _ := c.client.SCard(c.ctx, key).Result()
	return i
}

func (c *redisClientWrapper) Close() error {
	return c.client.Close()
}

func (c *redisClientWrapper) Exists(key string) bool {
	i, _ := c.client.Exists(c.ctx, key).Result()
	return i == RESULT_BOOL
}

type redisClientWrapper struct {
	client *redis.Client
	ctx    context.Context
	rs     *redsync.Redsync
}

func (c *redisClientWrapper) SetKey(key, field string, value interface{}) (bool, error) {
	return c.client.HMSet(c.ctx, key, field, value).Result()
}

func (c *redisClientWrapper) HGetAll(key string) (map[string]string, error) {
	return c.client.HGetAll(c.ctx, key).Result()
}

func (c *redisClientWrapper) HSet(key string, model interface{}) error {
	_, err := c.client.MSet(c.ctx, key, model).Result()
	return err
}

func (c *redisClientWrapper) Delete(key string) error {
	_, err := c.client.Del(c.ctx, key).Result()
	return err
}

func (c *redisClientWrapper) Get(key string) (string, error) {
	return c.client.Get(c.ctx, key).Result()
}

func (c *redisClientWrapper) SetNX(key string, value interface{}, expiration time.Duration) (bool, error) {
	return c.client.SetNX(c.ctx, key, value, expiration).Result()
}

func (c *redisClientWrapper) HMValues(key string, model interface{}) error {

	err := c.client.HGetAll(c.ctx, key).Scan(model)

	if err != nil {
		return err
	}
	return nil
}

func (c *redisClientWrapper) Toggle(key, field string, value bool) error {
	_, err := c.client.HSet(c.ctx, key, field, value).Result()
	return err
}

func (c *redisClientWrapper) Incr(key, field string, delta int64) int64 {
	result, err := c.client.HIncrBy(c.ctx, key, field, delta).Result()
	if err != nil {
		return math.MaxInt64
	}

	return result
}
