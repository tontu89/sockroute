// sockroute/internal/route/manager_windows_test.go
//go:build windows

package route

import "testing"

func TestWindowsRouteManager_Implements_Interface(t *testing.T) {
	var _ Manager = (*WindowsRouteManager)(nil)
}
