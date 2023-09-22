package support

import (
	"crypto/tls"
	"os"
	"strings"
	"ticket-counter/support/db"

	"github.com/redis/go-redis/v9"
)

func NewRedisClient() db.RedisClient {
	return createRedisClient()
}

func createRedisClient() db.RedisClient {
	cluster := strings.Compare(os.Getenv("REDIS_CLUSTER"), "true") == 0
	redisAddr := strings.Join([]string{os.Getenv("REDIS_HOST"), os.Getenv("REDIS_PORT")}, ":")

	var tlsConfig *tls.Config
	if os.Getenv("REDIS_SSL") == "true" {
		tlsConfig = &tls.Config{
			MinVersion:         tls.VersionTLS12,
			InsecureSkipVerify: true,
		}
	}

	var redisClient db.RedisClient
	if cluster {
		cluster := redis.NewClusterClient(&redis.ClusterOptions{
			MaxRetries: 3,
			Addrs:      []string{redisAddr},
			Username:   os.Getenv("REDIS_USERNAME"),
			Password:   os.Getenv("REDIS_PASSWORD"),
			TLSConfig:  tlsConfig,
		})
		redisClient = db.FromRedisClusterClient(cluster)

	} else {
		client := redis.NewClient(&redis.Options{
			Addr:      redisAddr,
			Username:  os.Getenv("REDIS_USERNAME"),
			Password:  os.Getenv("REDIS_PASSWORD"),
			TLSConfig: tlsConfig,
			PoolSize:  10,
		})
		redisClient = db.FromRedisClient(client)
	}
	return redisClient
}
