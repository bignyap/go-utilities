package kafka

import "fmt"

func NewProducer(cfg *BrokerConfig, opts *BaseProducerOptions) (Producer, error) {
	switch cfg.Provider {
	case "local":
		return NewLocalProducer(cfg.Config.(*LocalConfig), opts)
	case "aws":
		return NewAWSProducer(cfg.Config.(*AWSConfig), opts)
	default:
		return nil, fmt.Errorf("unsupported broker provider: %s", cfg.Provider)
	}
}

func NewConsumer(cfg *BrokerConfig, opts *BaseConsumerOptions) (Consumer, error) {
	switch cfg.Provider {
	case "local":
		return NewLocalConsumer(cfg.Config.(*LocalConfig), opts)
	case "aws":
		return NewAWSConsumer(cfg.Config.(*AWSConfig), opts)
	default:
		return nil, fmt.Errorf("unsupported broker provider: %s", cfg.Provider)
	}
}
