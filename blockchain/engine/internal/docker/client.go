package docker

import (
	"context"
	"fmt"
	"strings"

	"github.com/moby/moby/client"
)

type Manager struct {
	cli *client.Client
}

func New(host string) (*Manager, error) {
	if !strings.HasPrefix(host, "unix:///") {
		return nil, fmt.Errorf("Docker host must be a local Unix socket")
	}
	cli, err := client.New(client.WithHost(host))
	if err != nil {
		return nil, fmt.Errorf("create Docker client: %w", err)
	}
	return &Manager{cli: cli}, nil
}

func (m *Manager) Close() error {
	return m.cli.Close()
}

func (m *Manager) Ping(ctx context.Context) error {
	_, err := m.cli.Ping(ctx, client.PingOptions{})
	if err != nil {
		return fmt.Errorf("ping Docker: %w", err)
	}
	return nil
}
