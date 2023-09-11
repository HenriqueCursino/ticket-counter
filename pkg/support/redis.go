package support

import (
	"github.com/go-redsync/redsync/v4"
	"time"
)

const (
	RESULT_BOOL = int64(1)
)

var MUTEX_MAP = map[string]*redsync.Mutex{}

type RedisClient interface {
	SScan(key string, cursor uint64, match string, count int64) ([]string, uint64, error)
	HExists(key, field string) (bool, error)
	HGet(key string, field string) (string, error)
	HMGet(key, field string) (interface{}, error)
	HMSet(key string, fields map[string]interface{}) error

	HGetAll(key string) (map[string]string, error)

	HSet(key string, model interface{}) error
	Get(key string) (string, error)

	Delete(key string) error

	HMValues(key string, model interface{}) error
	SAdd(key string, members ...interface{})
	SCard(key string) int64
	Exists(key string) bool
	Close() error
	Incr(key, field string, delta int64) int64
	Toggle(key, field string, value bool) error

	SetKey(key, field string, value interface{}) (bool, error)

	SetNX(key string, value interface{}, expiration time.Duration) (bool, error)
}
