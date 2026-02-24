// sockroute/internal/route/manager_windows.go
//go:build windows

package route

import (
	"fmt"
	"net"
	"net/netip"
	"os/exec"
	"strings"
)

type WindowsRouteManager struct{}

func NewManager() *WindowsRouteManager {
	return &WindowsRouteManager{}
}

func (m *WindowsRouteManager) AddRoute(dst netip.Addr, gateway netip.Addr, ifIndex int) error {
	result, err := exec.Command("route", "add",
		dst.String(), "mask", "255.255.255.255",
		gateway.String(), "if", fmt.Sprintf("%d", ifIndex)).CombinedOutput()
	if err != nil {
		return fmt.Errorf("add route %s: %s: %w", dst, strings.TrimSpace(string(result)), err)
	}
	return nil
}

func (m *WindowsRouteManager) DeleteRoute(dst netip.Addr, gateway netip.Addr, ifIndex int) error {
	result, err := exec.Command("route", "delete", dst.String()).CombinedOutput()
	if err != nil {
		return fmt.Errorf("delete route %s: %s: %w", dst, strings.TrimSpace(string(result)), err)
	}
	return nil
}

func (m *WindowsRouteManager) SetInterfaceIP(ifIndex int, addr netip.Addr, mask string) error {
	name, err := getInterfaceNameByIndex(ifIndex)
	if err != nil {
		return err
	}
	result, err := exec.Command("netsh", "interface", "ipv4", "set", "address",
		fmt.Sprintf("name=%s", name),
		"source=static",
		fmt.Sprintf("addr=%s", addr),
		fmt.Sprintf("mask=%s", mask)).CombinedOutput()
	if err != nil {
		return fmt.Errorf("set IP on %s: %s: %w", name, strings.TrimSpace(string(result)), err)
	}
	return nil
}

func (m *WindowsRouteManager) GetInterfaceIndex(name string) (int, error) {
	iface, err := net.InterfaceByName(name)
	if err != nil {
		return 0, fmt.Errorf("find interface %q: %w", name, err)
	}
	return iface.Index, nil
}

func getInterfaceNameByIndex(index int) (string, error) {
	iface, err := net.InterfaceByIndex(index)
	if err != nil {
		return "", fmt.Errorf("find interface by index %d: %w", index, err)
	}
	return iface.Name, nil
}
