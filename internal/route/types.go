// sockroute/internal/route/types.go
package route

import "net/netip"

// Manager manages OS routing table entries.
type Manager interface {
	AddRoute(dst netip.Addr, gateway netip.Addr, ifIndex int) error
	DeleteRoute(dst netip.Addr, gateway netip.Addr, ifIndex int) error
	SetInterfaceIP(ifIndex int, addr netip.Addr, mask string) error
	GetInterfaceIndex(name string) (int, error)
}
