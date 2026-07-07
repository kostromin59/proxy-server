package traffic

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"proxy-server/internal/errs"
	"proxy-server/internal/event"
	"proxy-server/internal/model"
)

type Metric interface {
	Add(bytesCount int64, account, proxy string, timestamp time.Time)
}

type EventRepository interface {
	Create(ctx context.Context, dto model.CreateEventDTO) error
}

type service struct {
	metric    Metric
	eventRepo EventRepository
}

func NewService(metric Metric, eventRepo EventRepository) *service {
	return &service{
		metric:    metric,
		eventRepo: eventRepo,
	}
}

func (s *service) Listen(ctx context.Context, ch chan event.Traffic) {
	go func() {
		for {
			select {
			case v, ok := <-ch:
				if !ok {
					return
				}

				if v.EventName != event.TrafficName {
					continue
				}

				data, _ := json.Marshal(map[string]any{
					"account":     v.Account,
					"bytes_count": v.BytesCount,
					"proxy_type":  v.ProxyType,
				})

				if err := s.eventRepo.Create(ctx, model.CreateEventDTO{
					ID:   v.ID,
					Name: v.EventName,
					Date: v.CreatedAt,
					Data: data,
				}); err != nil {
					switch {
					case errors.Is(err, errs.ErrEventAlreadyExists):
						continue
					default:
						slog.Error("unable to save event", slog.String("err", err.Error()))
						continue
					}
				}

				s.metric.Add(v.BytesCount, v.Account, v.Proxy, v.CreatedAt)
			case <-ctx.Done():
				return
			}
		}
	}()
}
