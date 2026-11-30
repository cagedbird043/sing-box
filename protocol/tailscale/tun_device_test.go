//go:build with_tailscale && !windows

package tailscale

import (
	"testing"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-tun"
)

type countingSystemTun struct {
	tun.Tun
	closes int
}

func (t *countingSystemTun) Close() error {
	t.closes++
	return nil
}

func TestSystemTunClosedOnceByEngineAndScope(t *testing.T) {
	scope := adapter.NewScope(t.Context(), nil)
	systemTun := new(countingSystemTun)
	device, err := newScopedTunDeviceAdapter(scope, systemTun, 1500, nil)
	if err != nil {
		t.Fatal(err)
	}
	scope.Add(device.Close) // Closing tsnet closes the device before the earlier scope cleanup.
	if err := scope.Close(); err != nil {
		t.Fatal(err)
	}
	if systemTun.closes != 1 {
		t.Fatalf("system TUN closed %d times, want 1", systemTun.closes)
	}
}
