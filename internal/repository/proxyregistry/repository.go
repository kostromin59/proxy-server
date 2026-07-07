package proxyregistry

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"proxy-server/internal/errs"
	"proxy-server/internal/model"

	"github.com/redis/go-redis/v9"
)

type repository struct {
	client *redis.Client
}

func NewRepository(client *redis.Client) *repository {
	return &repository{
		client: client,
	}
}

func (r *repository) Set(ctx context.Context, proxies []model.Proxy) error {
	const op = "repository.proxyregistry.Set"

	m := make(map[string][]Record)
	for _, p := range proxies {
		key := r.buildFilterKey(p.ProxyParams)

		value, ok := m[key]
		if !ok {
			value = make([]Record, 0, 1)
		}

		value = append(value, ProxyToRecord(p))

		m[key] = value
	}

	tx := r.client.TxPipeline()

	// Delete proxies
	keys, err := r.client.Keys(ctx, r.buildProxyKey("*")).Result()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if len(keys) != 0 {
		delStatus := tx.Del(ctx, keys...)
		if delStatus.Err() != nil && !errors.Is(delStatus.Err(), redis.Nil) {
			return fmt.Errorf("%s: %w", op, delStatus.Err())
		}
	}

	// Delete indexes
	indexKeys, err := r.client.Keys(ctx, r.buildIndexKey("*")).Result()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if len(indexKeys) != 0 {
		indexDelStatus := tx.Del(ctx, indexKeys...)
		if indexDelStatus.Err() != nil && !errors.Is(indexDelStatus.Err(), redis.Nil) {
			return fmt.Errorf("%s: %w", op, indexDelStatus.Err())
		}
	}

	// Set new proxies
	for k, v := range m {
		encoded, err := json.Marshal(v)
		if err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}

		status := tx.Set(ctx, r.buildProxyKey(k), encoded, 0)
		if status.Err() != nil && !errors.Is(status.Err(), redis.Nil) {
			return fmt.Errorf("%s: %w", op, status.Err())
		}
	}

	if _, err := tx.Exec(ctx); err != nil && !errors.Is(err, redis.Nil) {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *repository) Next(ctx context.Context, filters model.ProxyParams) (model.Proxy, error) {
	const op = "repository.proxyregistry.Next"

	filterKey := r.buildFilterKey(filters)

	records, err := r.findRecords(ctx, r.buildProxyKey(filterKey))
	if err != nil {
		return model.Proxy{}, fmt.Errorf("%s: %w", op, err)
	}

	indexKey := r.buildIndexKey(r.buildFilterKey(filters))
	index, err := r.client.Incr(ctx, indexKey).Result()
	if err != nil {
		return model.Proxy{}, fmt.Errorf("%s: %w", op, err)
	}
	index -= 1

	if index >= int64(len(records)) {
		index = 0
		resetIndexStatus := r.client.Set(ctx, indexKey, 1, 0)
		if resetIndexStatus.Err() != nil && !errors.Is(resetIndexStatus.Err(), redis.Nil) {
			return model.Proxy{}, fmt.Errorf("%s: %w", op, resetIndexStatus.Err())
		}
	}

	record := records[index]
	proxy, err := RecordToProxy(record)
	if err != nil {
		return model.Proxy{}, fmt.Errorf("%s: %w", op, err)
	}

	return proxy, nil
}

func (r *repository) FindAll(ctx context.Context, filters model.ProxyParams) ([]model.Proxy, error) {
	const op = "repository.proxyregistry.FindAll"

	records, err := r.findRecords(ctx, r.buildProxyKey(r.buildFilterKey(filters)))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	proxies, err := RecordsToProxies(records)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return proxies, nil
}

func (r *repository) findRecords(ctx context.Context, key string) ([]Record, error) {
	const op = "repository.proxyregistry.findRecords"

	keys, err := r.client.Keys(ctx, key).Result()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if len(keys) == 0 {
		return nil, fmt.Errorf("%s: %w", op, errs.ErrProxyNotFound)
	}

	rawProxies, err := r.client.MGet(ctx, keys...).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	records := make([]Record, 0, len(keys))
	for _, r := range rawProxies {
		raw, ok := r.(string)
		if !ok {
			continue
		}

		var current []Record
		if err := json.Unmarshal([]byte(raw), &current); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		for _, c := range current {
			if c.ExpiresAt.Before(time.Now()) {
				continue
			}

			records = append(records, c)
		}
	}

	if len(records) == 0 {
		return nil, fmt.Errorf("%s: %w", op, errs.ErrProxyNotFound)
	}

	return records, nil
}

func (r *repository) buildIndexKey(key string) string {
	return "proxyIndex:" + key
}

func (r *repository) buildProxyKey(key string) string {
	return "proxy:" + key
}

func (r *repository) buildFilterKey(filters model.ProxyParams) string {
	keys := [...]string{string(filters.Type), filters.Country, string(filters.Rotation), string(filters.Source)}
	for i, k := range keys {
		if k == "" {
			keys[i] = "*"
		}
	}

	return strings.Join(keys[:], ":")
}
