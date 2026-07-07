package config

type ProxyServer struct {
	Postgres          Postgres
	Redis             Redis
	Port              uint16   `envconfig:"PORT" default:"3666"`
	KafkaHosts        []string `envconfig:"KAFKA_HOSTS" required:"true"`
	TrafficKafkaTopic string   `envconfig:"TRAFFIC_KAFKA_TOPIC" required:"true"`
	// RecreateProxyKafkaTopic string   `envconfig:"RECREATE_PROXY_KAFKA_TOPIC" required:"true"`

	Debug bool `envconfig:"DEBUG" default:"true"`
}
