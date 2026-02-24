// sockroute/internal/route/sync_test.go
package route

import (
	"net/netip"
	"os"
	"path/filepath"
	"testing"
)

type mockManager struct {
	added   []netip.Addr
	deleted []netip.Addr
}

func (m *mockManager) AddRoute(dst netip.Addr, gateway netip.Addr, ifIndex int) error {
	m.added = append(m.added, dst)
	return nil
}

func (m *mockManager) DeleteRoute(dst netip.Addr, gateway netip.Addr, ifIndex int) error {
	m.deleted = append(m.deleted, dst)
	return nil
}

func (m *mockManager) SetInterfaceIP(ifIndex int, addr netip.Addr, mask string) error {
	return nil
}

func (m *mockManager) GetInterfaceIndex(name string) (int, error) {
	return 1, nil
}

func TestRouteSync_InitialLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ips.txt")
	os.WriteFile(path, []byte("10.0.0.1\n10.0.0.2\n"), 0644)

	mock := &mockManager{}
	gw := netip.MustParseAddr("192.168.1.1")
	sync := NewSync(mock, gw, 1, path)

	if err := sync.Reload(); err != nil {
		t.Fatal(err)
	}

	if len(mock.added) != 2 {
		t.Errorf("added %d routes, want 2", len(mock.added))
	}
	if len(mock.deleted) != 0 {
		t.Errorf("deleted %d routes, want 0", len(mock.deleted))
	}
}

func TestRouteSync_ReloadWithChanges(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ips.txt")
	os.WriteFile(path, []byte("10.0.0.1\n10.0.0.2\n10.0.0.3\n"), 0644)

	mock := &mockManager{}
	gw := netip.MustParseAddr("192.168.1.1")
	sync := NewSync(mock, gw, 1, path)
	sync.Reload()

	// Reset mock
	mock.added = nil
	mock.deleted = nil

	// Update file: remove 10.0.0.1, keep 10.0.0.2, add 10.0.0.4
	os.WriteFile(path, []byte("10.0.0.2\n10.0.0.3\n10.0.0.4\n"), 0644)
	if err := sync.Reload(); err != nil {
		t.Fatal(err)
	}

	if len(mock.added) != 1 {
		t.Errorf("added %d routes, want 1", len(mock.added))
	}
	if len(mock.deleted) != 1 {
		t.Errorf("deleted %d routes, want 1", len(mock.deleted))
	}
}

func TestRouteSync_RemoveAll(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ips.txt")
	os.WriteFile(path, []byte("10.0.0.1\n10.0.0.2\n"), 0644)

	mock := &mockManager{}
	gw := netip.MustParseAddr("192.168.1.1")
	sync := NewSync(mock, gw, 1, path)
	sync.Reload()

	mock.added = nil
	mock.deleted = nil

	sync.RemoveAll()

	if len(mock.deleted) != 2 {
		t.Errorf("deleted %d routes, want 2", len(mock.deleted))
	}
}
