// sockroute/internal/route/iplist_test.go
package route

import (
	"net/netip"
	"os"
	"path/filepath"
	"testing"
)

func TestParseIPList_ValidFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ips.txt")
	content := `10.53.121.71	# Profile Dev1
10.53.121.158	# Profile Pre-Prod
172.30.72.39 	#Profile-Dev3
`
	os.WriteFile(path, []byte(content), 0644)

	ips, err := ParseIPListFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []netip.Addr{
		netip.MustParseAddr("10.53.121.71"),
		netip.MustParseAddr("10.53.121.158"),
		netip.MustParseAddr("172.30.72.39"),
	}
	if len(ips) != len(expected) {
		t.Fatalf("got %d IPs, want %d", len(ips), len(expected))
	}
	for i, ip := range ips {
		if ip != expected[i] {
			t.Errorf("ip[%d] = %v, want %v", i, ip, expected[i])
		}
	}
}

func TestParseIPList_SkipsInvalidAndEmpty(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ips.txt")
	content := `10.53.121.71
# full line comment

not-an-ip
10.53.121.158
`
	os.WriteFile(path, []byte(content), 0644)

	ips, err := ParseIPListFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ips) != 2 {
		t.Fatalf("got %d IPs, want 2", len(ips))
	}
}

func TestParseIPList_Deduplicates(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ips.txt")
	content := `10.53.7.148
10.53.121.71
10.53.7.148
`
	os.WriteFile(path, []byte(content), 0644)

	ips, err := ParseIPListFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ips) != 2 {
		t.Fatalf("got %d IPs, want 2 (deduplicated)", len(ips))
	}
}

func TestParseIPList_FileNotFound(t *testing.T) {
	_, err := ParseIPListFile("/nonexistent/path.txt")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}
