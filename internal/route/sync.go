// sockroute/internal/route/sync.go
package route

import (
	"log"
	"net/netip"
)

// Sync manages route synchronization by reading a file of desired IPs,
// computing the diff against the currently installed routes, and applying
// the necessary add/delete operations via a Manager.
type Sync struct {
	manager Manager
	gateway netip.Addr
	ifIndex int
	ipFile  string
	current []netip.Addr
}

// NewSync creates a new Sync instance. It does not perform any route
// operations until Reload is called.
func NewSync(manager Manager, gateway netip.Addr, ifIndex int, ipFile string) *Sync {
	return &Sync{
		manager: manager,
		gateway: gateway,
		ifIndex: ifIndex,
		ipFile:  ipFile,
	}
}

// Reload reads the IP list file, computes the diff against the current
// set of routes, and applies the necessary additions and deletions.
// Errors from individual route operations are logged but do not stop
// processing; only file-read errors are returned.
func (s *Sync) Reload() error {
	desired, err := ParseIPListFile(s.ipFile)
	if err != nil {
		return err
	}

	toAdd, toRemove := DiffRoutes(s.current, desired)

	for _, ip := range toRemove {
		if err := s.manager.DeleteRoute(ip, s.gateway, s.ifIndex); err != nil {
			log.Printf("warning: failed to delete route %s: %v", ip, err)
		}
	}

	for _, ip := range toAdd {
		if err := s.manager.AddRoute(ip, s.gateway, s.ifIndex); err != nil {
			log.Printf("warning: failed to add route %s: %v", ip, err)
		}
	}

	s.current = desired
	log.Printf("route sync: added %d, removed %d, total %d", len(toAdd), len(toRemove), len(desired))
	return nil
}

// RemoveAll deletes all currently tracked routes and clears the internal state.
// This is intended to be called during shutdown/cleanup.
func (s *Sync) RemoveAll() {
	for _, ip := range s.current {
		if err := s.manager.DeleteRoute(ip, s.gateway, s.ifIndex); err != nil {
			log.Printf("warning: failed to cleanup route %s: %v", ip, err)
		}
	}
	s.current = nil
}
