// sockroute/internal/route/diff.go
package route

import "net/netip"

// DiffRoutes compares current and desired IP lists.
// Returns IPs to add and IPs to remove.
func DiffRoutes(current, desired []netip.Addr) (toAdd, toRemove []netip.Addr) {
	currentSet := make(map[netip.Addr]struct{}, len(current))
	for _, ip := range current {
		currentSet[ip] = struct{}{}
	}

	desiredSet := make(map[netip.Addr]struct{}, len(desired))
	for _, ip := range desired {
		desiredSet[ip] = struct{}{}
	}

	for _, ip := range desired {
		if _, exists := currentSet[ip]; !exists {
			toAdd = append(toAdd, ip)
		}
	}

	for _, ip := range current {
		if _, exists := desiredSet[ip]; !exists {
			toRemove = append(toRemove, ip)
		}
	}

	return toAdd, toRemove
}
