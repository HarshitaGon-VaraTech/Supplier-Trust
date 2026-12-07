package docker

import (
	"context"
	"fmt"
	"github.com/moby/moby/client"
)

func (m *Manager) PullImage(ctx context.Context, ref string) error {
	stream, err := m.cli.ImagePull(ctx, ref, client.ImagePullOptions{})
	if err != nil {
		return fmt.Errorf("pull image: %w", err)
	}
	defer stream.Close()
	if err := stream.Wait(ctx); err != nil {
		return fmt.Errorf("complete image pull: %w", err)
	}
	return nil
}

func (m *Manager) InspectImage(ctx context.Context, ref string) error {
	_, err := m.cli.ImageInspect(ctx, ref)
	if err != nil {
		return fmt.Errorf("inspect image: %w", err)
	}
	return nil
}
