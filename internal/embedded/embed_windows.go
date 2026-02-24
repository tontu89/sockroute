//go:build windows

package embedded

import _ "embed"

//go:embed assets/windows/tun2socks.exe
var tun2socksData []byte

//go:embed assets/windows/wintun.dll
var wintunDLLData []byte

func getAssets() map[string][]byte {
	return map[string][]byte{
		"tun2socks.exe": tun2socksData,
		"wintun.dll":    wintunDLLData,
	}
}

func Tun2SocksBinaryName() string {
	return "tun2socks.exe"
}
