package docker

import (
	"context"
	"testing"
	"time"
)

func TestVolumeLifecycle(t *testing.T) {
	m := testManager(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	name := demoName("volume")
	labels := map[string]string{"suppliertrust.purpose": "sdk-demo", "suppliertrust.demo-id": name}
	created, err := m.CreateVolume(ctx, name, labels)
	if err != nil {
		t.Fatal(err)
	}
	t.Log("created", created)
	info, err := m.InspectVolume(ctx, created)
	if err != nil {
		t.Fatal(err)
	}
	if info.Name != name || info.Labels["suppliertrust.demo-id"] != name {
		t.Fatal("volume ownership mismatch; do not remove")
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := m.RemoveVolume(ctx, created); err != nil {
			t.Error(err)
		}
	})
	if info.Driver != "local" {
		t.Fatal("unexpected volume driver")
	}
}
