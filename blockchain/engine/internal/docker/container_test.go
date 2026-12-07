package docker

import (
	"context"
	"fmt"
	"github.com/moby/moby/api/types/container"
	"testing"
	"time"
)

func demoName(kind string) string {
	return fmt.Sprintf("suppliertrust-demo-%s-%d", kind, time.Now().UnixNano())
}

func TestContainerLifecycle(t *testing.T) {
	m := testManager(t)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	name := demoName("container")
	id, err := m.CreateContainer(ctx, name, &container.Config{
		Image: demoImage, Cmd: []string{"sleep", "120"},
		Labels: map[string]string{"suppliertrust.purpose": "sdk-demo"},
	}, &container.HostConfig{NetworkMode: "none"})
	if err != nil {
		t.Fatal(err)
	}
	t.Log("created", name, id)
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if err := m.StopContainer(cleanup, id); err != nil {
			t.Log(err)
		}
		if err := m.RemoveContainer(cleanup, id); err != nil {
			t.Error(err)
		}
	})
	if err := m.StartContainer(ctx, id); err != nil {
		t.Fatal(err)
	}
	info, err := m.InspectContainer(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if info.State == nil || !info.State.Running {
		t.Fatal("container is not running")
	}
	if err := m.StopContainer(ctx, id); err != nil {
		t.Fatal(err)
	}
	info, err = m.InspectContainer(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if info.State == nil || info.State.Running {
		t.Fatal("container did not stop")
	}
}
