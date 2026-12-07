package docker

import (
	"context"
	"github.com/moby/moby/api/types/network"
	"github.com/moby/moby/client"
)

func (m *Manager) CreateNetwork(ctx context.Context, name string, labels map[string]string) (string, error) {
	result, err := m.cli.NetworkCreate(ctx, name, client.NetworkCreateOptions{
		Driver: "bridge", Labels: labels,
	})
	return result.ID, err
}

func (m *Manager) InspectNetwork(ctx context.Context, id string) (network.Inspect, error) {
	result, err := m.cli.NetworkInspect(ctx, id, client.NetworkInspectOptions{})
	return result.Network, err
}

func (m *Manager) RemoveNetwork(ctx context.Context, id string) error {
	_, err := m.cli.NetworkRemove(ctx, id, client.NetworkRemoveOptions{})
	return err
}
