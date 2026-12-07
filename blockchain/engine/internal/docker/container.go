package docker

import (
	"context"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
)

func (m *Manager) CreateContainer(ctx context.Context, name string, cfg *container.Config, host *container.HostConfig) (string, error) {
	result, err := m.cli.ContainerCreate(ctx, client.ContainerCreateOptions{
		Name: name, Config: cfg, HostConfig: host,
	})
	return result.ID, err
}

func (m *Manager) StartContainer(ctx context.Context, id string) error {
	_, err := m.cli.ContainerStart(ctx, id, client.ContainerStartOptions{})
	return err
}

func (m *Manager) InspectContainer(ctx context.Context, id string) (container.InspectResponse, error) {
	result, err := m.cli.ContainerInspect(ctx, id, client.ContainerInspectOptions{})
	return result.Container, err
}

func (m *Manager) StopContainer(ctx context.Context, id string) error {
	seconds := 5
	_, err := m.cli.ContainerStop(ctx, id, client.ContainerStopOptions{Timeout: &seconds})
	return err
}

func (m *Manager) RemoveContainer(ctx context.Context, id string) error {
	_, err := m.cli.ContainerRemove(ctx, id, client.ContainerRemoveOptions{})
	return err
}
