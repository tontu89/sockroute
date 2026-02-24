// sockroute/internal/route/manager_linux.go
//go:build linux

package route

import (
	"fmt"
	"net"
	"net/netip"

	"github.com/vishvananda/netlink"
)

type LinuxRouteManager struct{}

func NewManager() *LinuxRouteManager {
	return &LinuxRouteManager{}
}

func (m *LinuxRouteManager) AddRoute(dst netip.Addr, gateway netip.Addr, ifIndex int) error {
	route := &netlink.Route{
		LinkIndex: ifIndex,
		Dst: &net.IPNet{
			IP:   dst.AsSlice(),
			Mask: net.CIDRMask(32, 32),
		},
		Gw: gateway.AsSlice(),
	}
	if err := netlink.RouteAdd(route); err != nil {
		return fmt.Errorf("add route %s via %s: %w", dst, gateway, err)
	}
	return nil
}

func (m *LinuxRouteManager) DeleteRoute(dst netip.Addr, gateway netip.Addr, ifIndex int) error {
	route := &netlink.Route{
		LinkIndex: ifIndex,
		Dst: &net.IPNet{
			IP:   dst.AsSlice(),
			Mask: net.CIDRMask(32, 32),
		},
		Gw: gateway.AsSlice(),
	}
	if err := netlink.RouteDel(route); err != nil {
		return fmt.Errorf("delete route %s: %w", dst, err)
	}
	return nil
}

func (m *LinuxRouteManager) SetInterfaceIP(ifIndex int, addr netip.Addr, mask string) error {
	link, err := netlink.LinkByIndex(ifIndex)
	if err != nil {
		return fmt.Errorf("find interface %d: %w", ifIndex, err)
	}

	prefix, err := maskToPrefix(addr, mask)
	if err != nil {
		return err
	}

	nlAddr, err := netlink.ParseAddr(prefix.String())
	if err != nil {
		return fmt.Errorf("parse addr %s: %w", prefix, err)
	}

	if err := netlink.AddrAdd(link, nlAddr); err != nil {
		return fmt.Errorf("set IP %s on interface %d: %w", addr, ifIndex, err)
	}

	if err := netlink.LinkSetUp(link); err != nil {
		return fmt.Errorf("bring up interface %d: %w", ifIndex, err)
	}

	return nil
}

func (m *LinuxRouteManager) GetInterfaceIndex(name string) (int, error) {
	link, err := netlink.LinkByName(name)
	if err != nil {
		return 0, fmt.Errorf("find interface %q: %w", name, err)
	}
	return link.Attrs().Index, nil
}

func maskToPrefix(addr netip.Addr, mask string) (netip.Prefix, error) {
	m := net.ParseIP(mask)
	if m == nil {
		return netip.Prefix{}, fmt.Errorf("invalid mask %q", mask)
	}
	ones, _ := net.IPMask(m.To4()).Size()
	return netip.PrefixFrom(addr, ones), nil
}
