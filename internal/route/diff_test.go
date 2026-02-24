// sockroute/internal/route/diff_test.go
package route

import (
	"net/netip"
	"testing"
)

func TestDiffRoutes_AddNew(t *testing.T) {
	current := []netip.Addr{}
	desired := []netip.Addr{
		netip.MustParseAddr("10.0.0.1"),
		netip.MustParseAddr("10.0.0.2"),
	}

	toAdd, toRemove := DiffRoutes(current, desired)

	if len(toAdd) != 2 {
		t.Errorf("toAdd = %d, want 2", len(toAdd))
	}
	if len(toRemove) != 0 {
		t.Errorf("toRemove = %d, want 0", len(toRemove))
	}
}

func TestDiffRoutes_RemoveOld(t *testing.T) {
	current := []netip.Addr{
		netip.MustParseAddr("10.0.0.1"),
		netip.MustParseAddr("10.0.0.2"),
	}
	desired := []netip.Addr{}

	toAdd, toRemove := DiffRoutes(current, desired)

	if len(toAdd) != 0 {
		t.Errorf("toAdd = %d, want 0", len(toAdd))
	}
	if len(toRemove) != 2 {
		t.Errorf("toRemove = %d, want 2", len(toRemove))
	}
}

func TestDiffRoutes_Mixed(t *testing.T) {
	current := []netip.Addr{
		netip.MustParseAddr("10.0.0.1"),
		netip.MustParseAddr("10.0.0.2"),
		netip.MustParseAddr("10.0.0.3"),
	}
	desired := []netip.Addr{
		netip.MustParseAddr("10.0.0.2"),
		netip.MustParseAddr("10.0.0.4"),
	}

	toAdd, toRemove := DiffRoutes(current, desired)

	if len(toAdd) != 1 || toAdd[0] != netip.MustParseAddr("10.0.0.4") {
		t.Errorf("toAdd = %v, want [10.0.0.4]", toAdd)
	}
	if len(toRemove) != 2 {
		t.Errorf("toRemove = %d, want 2 (10.0.0.1, 10.0.0.3)", len(toRemove))
	}
}

func TestDiffRoutes_NoChange(t *testing.T) {
	ips := []netip.Addr{
		netip.MustParseAddr("10.0.0.1"),
		netip.MustParseAddr("10.0.0.2"),
	}

	toAdd, toRemove := DiffRoutes(ips, ips)

	if len(toAdd) != 0 {
		t.Errorf("toAdd = %d, want 0", len(toAdd))
	}
	if len(toRemove) != 0 {
		t.Errorf("toRemove = %d, want 0", len(toRemove))
	}
}
