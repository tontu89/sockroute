// sockroute/internal/config/config.go
package config

import (
	"fmt"
	"net/netip"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

type TunnelConfig struct {
	Proxy         string `toml:"proxy"`
	Gateway       string `toml:"gateway"`
	Subnet        string `toml:"subnet"`
	IPList        string `toml:"ip_list"`
	IPListAbsPath string `toml:"-"`
}

type Config struct {
	Tunnels map[string]*TunnelConfig `toml:"tunnels"`
}

func Load(path string) (*Config, error) {
	var cfg Config
	if _, err := toml.DecodeFile(path, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	if len(cfg.Tunnels) == 0 {
		return nil, fmt.Errorf("no tunnels defined in config")
	}

	configDir := filepath.Dir(path)

	for name, tc := range cfg.Tunnels {
		if tc.Proxy == "" {
			return nil, fmt.Errorf("tunnel %q: proxy is required", name)
		}
		if tc.Gateway == "" {
			return nil, fmt.Errorf("tunnel %q: gateway is required", name)
		}
		if _, err := netip.ParseAddr(tc.Gateway); err != nil {
			return nil, fmt.Errorf("tunnel %q: invalid gateway %q: %w", name, tc.Gateway, err)
		}
		if tc.IPList == "" {
			return nil, fmt.Errorf("tunnel %q: ip_list is required", name)
		}
		if tc.Subnet == "" {
			tc.Subnet = "255.255.255.0"
		}
		tc.IPListAbsPath = filepath.Join(configDir, tc.IPList)
	}

	return &cfg, nil
}
