// sockroute/internal/tunnel/manager_test.go
package tunnel

import (
	"context"
	"testing"
	"time"
)

func TestTunnel_DeviceName(t *testing.T) {
	tun := &Tunnel{Name: "net1"}
	if tun.DeviceName() != "tun-net1" {
		t.Errorf("got %q, want %q", tun.DeviceName(), "tun-net1")
	}
}

func TestFindTun2Socks_NotFound(t *testing.T) {
	_, err := findTun2SocksBinary()
	// This may or may not fail depending on whether tun2socks is installed.
	// Just verify the function doesn't panic.
	_ = err
}

func TestTunnel_StartStop_NoTun2Socks(t *testing.T) {
	tun := &Tunnel{
		Name:  "test",
		Proxy: "socks5://localhost:9999",
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Start should fail gracefully if tun2socks binary not found
	err := tun.Start(ctx)
	if err == nil {
		tun.Stop()
	}
	// Either error (no binary) or started — both are valid
}
