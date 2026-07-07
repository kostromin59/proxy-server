package config

type Registry struct {
	Redis      Redis
	Postgres   Postgres
	KafkaHosts []string `envconfig:"KAFKA_HOSTS" required:"true"`
	// RecreateProxyKafkaTopic string   `envconfig:"RECREATE_PROXY_KAFKA_TOPIC" required:"true"`
	ProxyMarketAPIKey string `envconfig:"PROXY_MARKET_API_KEY" required:"true"`
	RegistryPort      uint16 `envconfig:"REGISTRY_PORT" default:"3667"`
	Password          string `envconfig:"PASSWORD" required:"true"`

	Debug bool `envconfig:"DEBUG" default:"true"`
}
