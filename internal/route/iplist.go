// sockroute/internal/route/iplist.go
package route

import (
	"bufio"
	"fmt"
	"net/netip"
	"os"
	"strings"
)

// ParseIPListFile reads a file containing one IP address per line.
// Lines may contain trailing comments starting with '#'.
// Empty lines, full-line comments, and unparseable IPs are skipped.
// Duplicate addresses are removed, preserving first-seen order.
func ParseIPListFile(path string) ([]netip.Addr, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open ip list: %w", err)
	}
	defer f.Close()

	seen := make(map[netip.Addr]struct{})
	var ips []netip.Addr

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()

		// Strip comment
		if idx := strings.Index(line, "#"); idx >= 0 {
			line = line[:idx]
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		addr, err := netip.ParseAddr(line)
		if err != nil {
			continue // skip invalid IPs silently
		}

		if _, exists := seen[addr]; exists {
			continue
		}
		seen[addr] = struct{}{}
		ips = append(ips, addr)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read ip list: %w", err)
	}

	return ips, nil
}
