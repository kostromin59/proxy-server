package rediscontainer

import (
	"fmt"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/redis"
	"github.com/testcontainers/testcontainers-go/wait"
)

type RedisContainer struct {
	testcontainers.Container
	t *testing.T
}

func New(t *testing.T) *RedisContainer {
	t.Helper()

	container, err := redis.Run(t.Context(), "redis:8-trixie",
		testcontainers.WithWaitStrategy(wait.ForAll(
			wait.ForListeningPort("6379/tcp"),
		)),
	)
	if err != nil {
		t.Fatalf("unable to create generic container: %q", err)
	}
	t.Cleanup(func() {
		_ = container.Terminate(t.Context())
	})

	rc := &RedisContainer{
		Container: container,
		t:         t,
	}

	return rc
}

func (rc *RedisContainer) Addr() string {
	p, err := rc.MappedPort(rc.t.Context(), "6379")
	if err != nil {
		rc.t.Fatalf("unable to get mapped port: %q", err)
	}

	return fmt.Sprintf("%s:%s", "localhost", p.Port())
}
