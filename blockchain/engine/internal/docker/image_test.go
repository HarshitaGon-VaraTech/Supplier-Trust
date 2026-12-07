package docker

import (
	"context"
	"os"
	"testing"
	"time"
)

const demoImage = "docker.io/library/alpine:3.22"

func testManager(t *testing.T) *Manager {
	t.Helper()
	host := os.Getenv("DOCKER_TEST_HOST")
	if host == "" {
		t.Skip("local Docker integration test is opt-in")
	}
	m, err := New(host)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := m.Close(); err != nil {
			t.Error(err)
		}
	})
	return m
}

func TestImage(t *testing.T) {
	m := testManager(t)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := m.PullImage(ctx, demoImage); err != nil {
		t.Fatal(err)
	}
	if err := m.InspectImage(ctx, demoImage); err != nil {
		t.Fatal(err)
	}
}
