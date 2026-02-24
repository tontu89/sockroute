// sockroute/cmd/sockroute/main.go
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/netip"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"sockroute/internal/config"
	"sockroute/internal/route"
	svc "sockroute/internal/service"
	"sockroute/internal/tunnel"
	"sockroute/internal/watcher"
)

var version = "dev"

func main() {
	configPath := flag.String("config", "config.toml", "path to config file")
	showVersion := flag.Bool("version", false, "print version and exit")
	serviceCmd := flag.String("service", "", "service command: install, uninstall, start, stop, run")
	flag.Parse()

	if *showVersion {
		fmt.Println("sockroute", version)
		return
	}

	log.SetFlags(log.Ldate | log.Ltime | log.Lmsgprefix)

	if *serviceCmd != "" {
		stopCh := make(chan struct{})
		cfgPath := *configPath

		prog := &svc.Program{
			RunFunc: func() {
				runApp(cfgPath, stopCh)
			},
			StopFunc: func() {
				close(stopCh)
			},
		}

		s, err := svc.New("sockroute", "SockRoute Tunnel Manager", "Manages TUN tunnel interfaces and routes", prog)
		if err != nil {
			log.Fatalf("service error: %v", err)
		}

		switch *serviceCmd {
		case "install":
			err = s.Install()
		case "uninstall":
			err = s.Uninstall()
		case "start":
			err = s.Start()
		case "stop":
			err = s.Stop()
		case "run":
			err = s.Run()
		default:
			log.Fatalf("unknown service command: %s (use: install, uninstall, start, stop, run)", *serviceCmd)
		}
		if err != nil {
			log.Fatalf("service %s: %v", *serviceCmd, err)
		}
		log.Printf("service %s: success", *serviceCmd)
		return
	}

	// CLI foreground mode
	stopCh := make(chan struct{})
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		sig := <-sigCh
		log.Printf("received %s, shutting down...", sig)
		close(stopCh)
	}()

	runApp(*configPath, stopCh)
}

func runApp(configPath string, stop <-chan struct{}) {
	// Extract embedded tun2socks binary (and wintun.dll on Windows)
	if _, err := tunnel.ExtractEmbedded(); err != nil {
		log.Printf("warning: embedded extraction failed: %v (will look for tun2socks in PATH)", err)
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	log.Printf("loaded config with %d tunnel(s)", len(cfg.Tunnels))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	routeMgr := route.NewManager()

	type tunnelState struct {
		tunnel    *tunnel.Tunnel
		routeSync *route.Sync
	}
	states := make(map[string]*tunnelState)
	var watchPaths []string
	pathToTunnel := make(map[string]string)

	// Start all tunnels concurrently
	var wg sync.WaitGroup
	var mu sync.Mutex
	var startErrors []error

	for name, tc := range cfg.Tunnels {
		wg.Add(1)
		go func(name string, tc *config.TunnelConfig) {
			defer wg.Done()

			tun := &tunnel.Tunnel{
				Name:  name,
				Proxy: tc.Proxy,
			}

			if err := tun.Start(ctx); err != nil {
				mu.Lock()
				startErrors = append(startErrors, fmt.Errorf("tunnel %s: %w", name, err))
				mu.Unlock()
				return
			}

			// Wait for interface to appear (abort early if tun2socks exits)
			var ifIndex int
			for i := 0; i < 30; i++ {
				select {
				case <-stop:
					tun.Stop()
					return
				default:
				}
				time.Sleep(1 * time.Second)
				if !tun.Running() {
					break
				}
				idx, err := routeMgr.GetInterfaceIndex(tun.DeviceName())
				if err == nil {
					ifIndex = idx
					break
				}
				log.Printf("[%s] waiting for interface (%d/30)...", name, i+1)
			}
			if ifIndex == 0 {
				mu.Lock()
				startErrors = append(startErrors, fmt.Errorf("tunnel %s: interface %s did not appear", name, tun.DeviceName()))
				mu.Unlock()
				tun.Stop()
				return
			}

			// Set IP
			gw := netip.MustParseAddr(tc.Gateway)
			if err := routeMgr.SetInterfaceIP(ifIndex, gw, tc.Subnet); err != nil {
				log.Printf("[%s] warning: set IP failed: %v", name, err)
			}

			// Load routes
			rs := route.NewSync(routeMgr, gw, ifIndex, tc.IPListAbsPath)
			if err := rs.Reload(); err != nil {
				log.Printf("[%s] warning: initial route load failed: %v", name, err)
			}

			mu.Lock()
			states[name] = &tunnelState{tunnel: tun, routeSync: rs}
			watchPaths = append(watchPaths, tc.IPListAbsPath)
			pathToTunnel[tc.IPListAbsPath] = name
			mu.Unlock()

			log.Printf("[%s] tunnel ready (interface index %d, gateway %s)", name, ifIndex, tc.Gateway)
		}(name, tc)
	}

	wg.Wait()

	if len(startErrors) > 0 {
		for _, e := range startErrors {
			log.Printf("ERROR: %v", e)
		}
	}

	if len(states) == 0 {
		log.Fatal("no tunnels started successfully")
	}

	// Start file watcher
	var fw *watcher.Watcher
	if len(watchPaths) > 0 {
		fw, err = watcher.New(watchPaths, func(changedPath string) {
			name, ok := pathToTunnel[changedPath]
			if !ok {
				return
			}
			state, ok := states[name]
			if !ok {
				return
			}
			if err := state.routeSync.Reload(); err != nil {
				log.Printf("[%s] reload failed: %v", name, err)
			}
		})
		if err != nil {
			log.Printf("warning: file watcher failed to start: %v", err)
		} else {
			go fw.Run()
			log.Printf("file watcher started for %d file(s)", len(watchPaths))
		}
	}

	<-stop

	if fw != nil {
		fw.Close()
	}

	for name, state := range states {
		log.Printf("[%s] cleaning up routes...", name)
		state.routeSync.RemoveAll()
		state.tunnel.Stop()
	}

	log.Println("shutdown complete")
}
