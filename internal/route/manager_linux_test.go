// sockroute/internal/route/manager_linux_test.go
//go:build linux

package route

import (
	"net/netip"
	"testing"
)

func TestLinuxRouteManager_Implements_Interface(t *testing.T) {
	var _ Manager = (*LinuxRouteManager)(nil)
}

func TestMaskToPrefix(t *testing.T) {
	tests := []struct {
		addr     string
		mask     string
		expected string
	}{
		{"192.168.1.1", "255.255.255.0", "192.168.1.1/24"},
		{"10.0.0.1", "255.255.255.255", "10.0.0.1/32"},
		{"172.16.0.1", "255.255.0.0", "172.16.0.1/16"},
	}
	for _, tt := range tests {
		t.Run(tt.mask, func(t *testing.T) {
			prefix, err := maskToPrefix(netip.MustParseAddr(tt.addr), tt.mask)
			if err != nil {
				t.Fatal(err)
			}
			if prefix.String() != tt.expected {
				t.Errorf("got %s, want %s", prefix, tt.expected)
			}
		})
	}
}
