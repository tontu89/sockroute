package tunnel

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"sockroute/internal/embedded"
)

// Tun2SocksBinary holds the path to the tun2socks binary.
// Set by calling ExtractEmbedded() or manually before starting tunnels.
var Tun2SocksBinary string

// ExtractEmbedded extracts the embedded tun2socks binary (and wintun.dll on Windows)
// to a cache directory. Returns the path to the tun2socks binary.
func ExtractEmbedded() (string, error) {
	cacheDir, err := embedded.CacheDir()
	if err != nil {
		return "", err
	}

	path, err := embedded.Extract(cacheDir)
	if err != nil {
		return "", fmt.Errorf("extract embedded binaries: %w", err)
	}

	Tun2SocksBinary = path
	return path, nil
}

type Tunnel struct {
	Name  string
	Proxy string
	cmd   *exec.Cmd
	exited chan struct{} // closed when process exits
}

func (t *Tunnel) DeviceName() string {
	return "tun-" + t.Name
}

func (t *Tunnel) Start(ctx context.Context) error {
	binary, err := findTun2SocksBinary()
	if err != nil {
		return err
	}

	args := []string{"-device", t.DeviceName(), "-proxy", t.Proxy}
	t.cmd = exec.CommandContext(ctx, binary, args...)
	t.cmd.Stdout = os.Stdout
	t.cmd.Stderr = os.Stderr
	t.exited = make(chan struct{})

	log.Printf("[%s] starting tun2socks: %s %v", t.Name, binary, args)
	if err := t.cmd.Start(); err != nil {
		return fmt.Errorf("start tun2socks for %s: %w", t.Name, err)
	}

	// Monitor process in background
	go func() {
		t.cmd.Wait()
		close(t.exited)
	}()

	return nil
}

func (t *Tunnel) Stop() {
	if t.cmd != nil && t.cmd.Process != nil {
		log.Printf("[%s] stopping tun2socks", t.Name)
		t.cmd.Process.Kill()
		<-t.exited // wait for goroutine to finish
	}
}

func (t *Tunnel) Running() bool {
	select {
	case <-t.exited:
		return false
	default:
		return true
	}
}

func findTun2SocksBinary() (string, error) {
	// 1. Use pre-extracted embedded binary if available
	if Tun2SocksBinary != "" {
		if _, err := os.Stat(Tun2SocksBinary); err == nil {
			return Tun2SocksBinary, nil
		}
	}

	// 2. Check working directory
	names := []string{"tun2socks"}
	if runtime.GOOS == "windows" {
		names = []string{"tun2socks.exe", "tun2socks-windows-amd64.exe"}
	}

	for _, name := range names {
		if absPath, err := filepath.Abs(name); err == nil {
			if _, err := os.Stat(absPath); err == nil {
				return absPath, nil
			}
		}
	}

	// 3. Check PATH
	for _, name := range names {
		if path, err := exec.LookPath(name); err == nil {
			return path, nil
		}
	}

	return "", fmt.Errorf("tun2socks binary not found (run with embedded extraction or place tun2socks in PATH)")
}
