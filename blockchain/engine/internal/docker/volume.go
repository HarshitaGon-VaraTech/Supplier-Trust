package docker

import (
	"context"
	"github.com/moby/moby/api/types/volume"
	"github.com/moby/moby/client"
)

func (m *Manager) CreateVolume(ctx context.Context, name string, labels map[string]string) (string, error) {
	result, err := m.cli.VolumeCreate(ctx, client.VolumeCreateOptions{
		Name: name, Driver: "local", Labels: labels,
	})
	return result.Volume.Name, err
}

func (m *Manager) InspectVolume(ctx context.Context, name string) (volume.Volume, error) {
	result, err := m.cli.VolumeInspect(ctx, name, client.VolumeInspectOptions{})
	return result.Volume, err
}

func (m *Manager) RemoveVolume(ctx context.Context, name string) error {
	_, err := m.cli.VolumeRemove(ctx, name, client.VolumeRemoveOptions{})
	return err
}
