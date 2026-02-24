//go:build linux

package embedded

import _ "embed"

//go:embed assets/linux/tun2socks
var tun2socksData []byte

func getAssets() map[string][]byte {
	return map[string][]byte{
		"tun2socks": tun2socksData,
	}
}

func Tun2SocksBinaryName() string {
	return "tun2socks"
}
