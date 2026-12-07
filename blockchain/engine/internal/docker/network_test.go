package docker

import (
	"context"
	"testing"
	"time"
)

func TestNetworkLifecycle(t *testing.T) {
	m := testManager(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	name := demoName("network")
	id, err := m.CreateNetwork(ctx, name, map[string]string{"suppliertrust.purpose": "sdk-demo"})
	if err != nil {
		t.Fatal(err)
	}
	t.Log("created", name, id)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := m.RemoveNetwork(ctx, id); err != nil {
			t.Error(err)
		}
	})
	info, err := m.InspectNetwork(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if info.Name != name || info.Driver != "bridge" {
		t.Fatal("unexpected network")
	}
}
