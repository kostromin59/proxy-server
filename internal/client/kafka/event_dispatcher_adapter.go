package kafka

import (
	"encoding/json"
	"log/slog"

	"github.com/IBM/sarama"
)

type AsyncDispatcher struct {
	producer sarama.AsyncProducer
	topic    string
}

func NewAsyncDispatcher(producer sarama.AsyncProducer, topic string) *AsyncDispatcher {
	return &AsyncDispatcher{
		producer: producer,
		topic:    topic,
	}
}

func (ad *AsyncDispatcher) AsyncDispatch(v any) {
	const op = "kafka.AsyncDispatcher.AsyncDispatch"

	jsonValue, err := json.Marshal(v)
	if err != nil {
		slog.Error("marshal kafka event error", slog.String("op", op), slog.String("err", err.Error()))
		return
	}

	ad.producer.Input() <- &sarama.ProducerMessage{
		Topic: ad.topic,
		Value: sarama.ByteEncoder(jsonValue),
	}
}
