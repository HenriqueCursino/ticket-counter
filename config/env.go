package config

type Env struct {
	RedisHost    string `mapstructure:"REDIS_HOST"`
	RedisPort    string `mapstructure:"REDIS_PORT" validate:"numeric"`
	RedisSSL     string `mapstructure:"REDIS_SSL"`
	RedisCluster string `mapstructure:"REDIS_CLUSTER"`
	ServerPort   string `mapstructure:"SERVER_PORT" validate:"numeric"`
}
