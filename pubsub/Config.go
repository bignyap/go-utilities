package pubsub

type Config struct {
	Type            string
	Enabled         bool
	Namespace       string
	EnableTelemetry bool // Enable OpenTelemetry tracing for pubsub operations
	Redis           *RedisConfig
	Kafka           *KafkaConfig
}

type RedisConfig struct {
	URL        string
	Password   string
	UseTLS     bool
	UseCluster bool
}

type KafkaConfig struct {
	Brokers  []string
	GroupID  string
	Topic    string
	Username string
	Password string
	UseTLS   bool
}
