package kafka

import (
	"context"
	"encoding/json"
	"sync"

	"github.com/IBM/sarama"
)

func NewListener[T any](ctx context.Context, consumer sarama.Consumer, topic string, offset int64) (chan T, error) {
	ch := make(chan T)
	wg := new(sync.WaitGroup)

	partitions, err := consumer.Partitions(topic)
	if err != nil {
		return nil, err
	}

	for _, p := range partitions {
		partitionConsumer, err := consumer.ConsumePartition(topic, p, offset)
		if err != nil {
			return nil, err
		}

		wg.Go(func() {
			defer partitionConsumer.Close()

			messages := partitionConsumer.Messages()
			for {
				select {
				case msg := <-messages:
					var value T
					if err := json.Unmarshal(msg.Value, &value); err != nil {
						continue
					}

					ch <- value

				case <-ctx.Done():
					return
				}
			}
		})
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	return ch, nil
}
