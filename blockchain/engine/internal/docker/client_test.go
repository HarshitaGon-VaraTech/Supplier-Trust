package docker

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestRejectRemoteHost(t *testing.T) {
	if _, err := New("tcp://localhost:2375"); err == nil {
		t.Fatal("expected remote host rejection")
	}
}

func TestDockerPing(t *testing.T) {
	host := os.Getenv("DOCKER_TEST_HOST")
	if host == "" {
		t.Skip("set DOCKER_TEST_HOST to run local Docker integration tests")
	}
	m, err := New(host)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := m.Ping(ctx); err != nil {
		t.Fatal(err)
	}
}
