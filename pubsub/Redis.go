package pubsub

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"

	"github.com/bignyap/go-utilities/redis"
	goredis "github.com/redis/go-redis/v9"
)

type RedisPubSub struct {
	rdb            goredis.UniversalClient
	namespace      string
	streamPub      StreamPublisher
	streamConsumer StreamConsumer
	mu             sync.Mutex
	subs           []*goredis.PubSub
}

func NewRedisPubSub(cfg Config) (PubSubClient, error) {
	if !cfg.Enabled {
		return &noopPubSub{}, nil
	}

	rdb, err := redis.New(context.Background(), redis.Config{
		Addr:            cfg.Redis.URL,
		Password:        cfg.Redis.Password,
		UseTLS:          cfg.Redis.UseTLS,
		UseCluster:      cfg.Redis.UseCluster,
		EnableTelemetry: cfg.EnableTelemetry,
	})
	if err != nil {
		return nil, err
	}

	return &RedisPubSub{
		rdb:            rdb,
		namespace:      cfg.Namespace,
		streamPub:      NewRedisStreamPublisher(rdb, cfg.Namespace),
		streamConsumer: NewRedisStreamConsumer(rdb, cfg.Namespace),
		subs:           make([]*goredis.PubSub, 0),
	}, nil
}

func (r *RedisPubSub) Publish(ctx context.Context, channel string, message interface{}) error {
	bytes, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to encode message: %w", err)
	}
	return r.rdb.Publish(ctx, prefixKey(r.namespace, channel), bytes).Err()
}

func (r *RedisPubSub) Subscribe(ctx context.Context, channel string, handler MessageHandler) error {
	sub := r.rdb.Subscribe(ctx, prefixKey(r.namespace, channel))
	ch := sub.Channel()

	r.mu.Lock()
	r.subs = append(r.subs, sub)
	r.mu.Unlock()

	go func() {
		defer func() {
			_ = sub.Close()
		}()
		for {
			select {
			case <-ctx.Done():
				return
			case msg, ok := <-ch:
				if !ok {
					return
				}
				err := handler(ctx, []byte(msg.Payload))
				if err != nil {
					log.Printf("pubsub handler error on channel %s: %v", channel, err)
				}
			}
		}
	}()
	return nil
}

// ConsumeStream reads messages from a Redis stream using a consumer group.
func (r *RedisPubSub) ConsumeStream(ctx context.Context, stream, group, consumer string, handler StreamMessageHandler, opts ...ConsumerOption) error {
	return r.streamConsumer.ConsumeStream(ctx, stream, group, consumer, handler, opts...)
}

// PublishStream publishes an event or arbitrary payload to a Redis stream.
func (r *RedisPubSub) PublishStream(ctx context.Context, stream string, message interface{}, opts ...StreamOption) (string, error) {
	return r.streamPub.PublishStream(ctx, stream, message, opts...)
}

// PublishStreamMap publishes explicit key-value fields to a Redis stream.
func (r *RedisPubSub) PublishStreamMap(ctx context.Context, stream string, values map[string]interface{}, opts ...StreamOption) (string, error) {
	return r.streamPub.PublishStreamMap(ctx, stream, values, opts...)
}

// Redis returns the underlying Redis UniversalClient.
func (r *RedisPubSub) Redis() goredis.UniversalClient {
	return r.rdb
}

func (r *RedisPubSub) Close() error {
	r.mu.Lock()
	for _, s := range r.subs {
		_ = s.Close()
	}
	r.subs = nil
	r.mu.Unlock()
	return r.rdb.Close()
}
