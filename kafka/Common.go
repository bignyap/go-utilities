package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/IBM/sarama"
)

type TopicQueue struct {
	Producer sarama.SyncProducer
	Topic    string
}

func (tq *TopicQueue) GenerateKafkaMessage(payload interface{}) (*sarama.ProducerMessage, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal message: %w", err)
	}
	return &sarama.ProducerMessage{
		Topic: tq.Topic,
		Value: sarama.ByteEncoder(data),
	}, nil
}

func (tq *TopicQueue) SendMessage(payload interface{}) error {
	msg, err := tq.GenerateKafkaMessage(payload)
	if err != nil {
		return fmt.Errorf("failed to generate Kafka message: %w", err)
	}
	_, _, err = tq.Producer.SendMessage(msg)
	if err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}
	return nil
}

func getBrokerAddresses(brokerSasl string) []string {
	return strings.Split(brokerSasl, ",")
}

// NewSaramaConfig builds a base sarama.Config with optional SASL/TLS settings.
func NewSaramaConfig(username, password string, useTLS bool) *sarama.Config {
	config := sarama.NewConfig()
	config.Producer.RequiredAcks = sarama.WaitForAll
	config.Producer.Return.Successes = true
	config.Producer.Return.Errors = true
	config.Producer.Retry.Max = 5
	config.Producer.Retry.Backoff = 200 * time.Millisecond
	config.Consumer.Return.Errors = true

	if username != "" && password != "" {
		config.Net.SASL.Enable = true
		config.Net.SASL.User = username
		config.Net.SASL.Password = password
	}
	if useTLS {
		config.Net.TLS.Enable = true
	}

	return config
}

type consumerGroupHandler struct {
	ctx     context.Context
	handler func(context.Context, *sarama.ConsumerMessage) error
}

// NewConsumerGroupHandler wraps a context-aware message handler into a sarama.ConsumerGroupHandler.
func NewConsumerGroupHandler(ctx context.Context, handler func(context.Context, *sarama.ConsumerMessage) error) sarama.ConsumerGroupHandler {
	return &consumerGroupHandler{ctx: ctx, handler: handler}
}

func (h *consumerGroupHandler) Setup(_ sarama.ConsumerGroupSession) error   { return nil }
func (h *consumerGroupHandler) Cleanup(_ sarama.ConsumerGroupSession) error { return nil }
func (h *consumerGroupHandler) ConsumeClaim(sess sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for msg := range claim.Messages() {
		if err := h.handler(h.ctx, msg); err != nil {
			fmt.Printf("Handler error: %v\n", err)
		}
		sess.MarkMessage(msg, "")
	}
	return nil
}
