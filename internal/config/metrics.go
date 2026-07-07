package config

type Metrics struct {
	Postgres          Postgres
	Redis             Redis
	MetricsPort       uint16   `envconfig:"METRICS_PORT" default:"3665"`
	KafkaHosts        []string `envconfig:"KAFKA_HOSTS" required:"true"`
	TrafficKafkaTopic string   `envconfig:"TRAFFIC_KAFKA_TOPIC" required:"true"`
	Password          string   `envconfig:"PASSWORD" required:"true"`

	Debug bool `envconfig:"DEBUG" default:"true"`
}
