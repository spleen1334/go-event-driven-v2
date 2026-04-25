package message

import (
	"context"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill-redisstream/pkg/redisstream"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/redis/go-redis/v9"
)

func NewRedisPublisher(rdb *redis.Client, watermillLogger watermill.LoggerAdapter) message.Publisher {
	var pub message.Publisher
	pub, err := redisstream.NewPublisher(redisstream.PublisherConfig{
		Client: rdb,
	}, watermillLogger)
	if err != nil {
		panic(err)
	}

	return pub
}

func NewRedisClient(addr string) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr: addr,
		// Go 1.25 made GOMAXPROCS container-aware, which lowers the go-redis default pool size
		// (10 x GOMAXPROCS) in small containers. With many consumer groups each holding
		// blocking XREADGROUP connections, publishers can starve. Raise the limit to be safe.
		PoolSize: 200,
	})
}

func NewRedisSubscriber(rdb *redis.Client, watermillLogger watermill.LoggerAdapter, consumerGroup string) message.Subscriber {
	var sub message.Subscriber
	sub, err := redisstream.NewSubscriber(redisstream.SubscriberConfig{
		Client:        rdb,
		ConsumerGroup: consumerGroup,
	}, watermillLogger)
	if err != nil {
		panic(err)
	}

	return sub
}

type Action func(ctx context.Context) error

func ProcessMessages(sub message.Subscriber, action Action) {
	messages, err := sub.Subscribe(context.Background(), "orders-placed")
	if err != nil {
		panic(err)
	}

	for msg := range messages {
		if err := action(msg.Context()); err != nil {
			msg.Nack()
		} else {
			msg.Ack()
		}
	}
}
