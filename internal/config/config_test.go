// sockroute/internal/config/config_test.go
package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig_ValidConfig(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.toml")
	content := `
[tunnels.net1]
proxy = "socks5://192.168.4.205:8889"
gateway = "192.222.222.1"
subnet = "255.255.255.0"
ip_list = "net1_ips.txt"

[tunnels.net2]
proxy = "socks5://localhost:8899"
gateway = "192.111.111.1"
subnet = "255.255.255.0"
ip_list = "net2_ips.txt"
`
	os.WriteFile(configPath, []byte(content), 0644)

	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cfg.Tunnels) != 2 {
		t.Fatalf("expected 2 tunnels, got %d", len(cfg.Tunnels))
	}
	net1 := cfg.Tunnels["net1"]
	if net1.Proxy != "socks5://192.168.4.205:8889" {
		t.Errorf("net1 proxy = %q", net1.Proxy)
	}
	if net1.Gateway != "192.222.222.1" {
		t.Errorf("net1 gateway = %q", net1.Gateway)
	}
	if net1.Subnet != "255.255.255.0" {
		t.Errorf("net1 subnet = %q", net1.Subnet)
	}
	if net1.IPList != "net1_ips.txt" {
		t.Errorf("net1 ip_list = %q", net1.IPList)
	}
}

func TestLoadConfig_IPListPathRelativeToConfig(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.toml")
	content := `
[tunnels.net1]
proxy = "socks5://localhost:1080"
gateway = "10.0.0.1"
subnet = "255.255.255.0"
ip_list = "lists/net1.txt"
`
	os.WriteFile(configPath, []byte(content), 0644)

	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := filepath.Join(dir, "lists/net1.txt")
	if cfg.Tunnels["net1"].IPListAbsPath != expected {
		t.Errorf("ip_list abs path = %q, want %q", cfg.Tunnels["net1"].IPListAbsPath, expected)
	}
}

func TestLoadConfig_ValidationErrors(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{
			name:    "missing proxy",
			content: "[tunnels.net1]\ngateway = \"10.0.0.1\"\nsubnet = \"255.255.255.0\"\nip_list = \"ips.txt\"\n",
		},
		{
			name:    "missing gateway",
			content: "[tunnels.net1]\nproxy = \"socks5://localhost:1080\"\nsubnet = \"255.255.255.0\"\nip_list = \"ips.txt\"\n",
		},
		{
			name:    "missing ip_list",
			content: "[tunnels.net1]\nproxy = \"socks5://localhost:1080\"\ngateway = \"10.0.0.1\"\nsubnet = \"255.255.255.0\"\n",
		},
		{
			name:    "invalid gateway IP",
			content: "[tunnels.net1]\nproxy = \"socks5://localhost:1080\"\ngateway = \"not-an-ip\"\nsubnet = \"255.255.255.0\"\nip_list = \"ips.txt\"\n",
		},
		{
			name:    "no tunnels defined",
			content: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			configPath := filepath.Join(dir, "config.toml")
			os.WriteFile(configPath, []byte(tt.content), 0644)

			_, err := Load(configPath)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
		})
	}
}

func TestLoadConfig_DefaultSubnet(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.toml")
	content := `
[tunnels.net1]
proxy = "socks5://localhost:1080"
gateway = "10.0.0.1"
ip_list = "ips.txt"
`
	os.WriteFile(configPath, []byte(content), 0644)

	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Tunnels["net1"].Subnet != "255.255.255.0" {
		t.Errorf("default subnet = %q, want 255.255.255.0", cfg.Tunnels["net1"].Subnet)
	}
}
