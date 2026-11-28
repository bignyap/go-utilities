package main

import (
	"context"
	"fmt"
	"log"

	"github.com/IBM/sarama"
	"github.com/bignyap/go-utilities/kafka"
)

func main() {
	cfg := &kafka.LocalConfig{
		BrokerSasl: "localhost:9092",
		Topic:      "example-topic",
		GroupID:    "example-group",
	}

	producer, err := kafka.NewLocalProducer(cfg, nil)
	if err != nil {
		log.Fatalf("failed to create producer: %v", err)
	}
	defer producer.Close()

	if err := producer.SendMessage(map[string]string{"event": "user.created"}); err != nil {
		log.Fatalf("failed to send message: %v", err)
	}

	consumer, err := kafka.NewLocalConsumer(cfg, nil)
	if err != nil {
		log.Fatalf("failed to create consumer: %v", err)
	}
	defer consumer.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	_ = consumer.Start(ctx, cfg.Topic, func(msg *sarama.ConsumerMessage) error {
		fmt.Printf("Received message: %s\n", string(msg.Value))
		cancel()
		return nil
	})
}
