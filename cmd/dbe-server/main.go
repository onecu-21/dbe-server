// SPDX-License-Identifier: GPL-2.0-or-later

// Command dbe-server serves DBE's internal *.localhost domains on the loopback interface.
package main

import (
	"context"
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"dbe/internal/server"
)

func main() {
	// Chromium may resolve *.localhost to either loopback address, so listen on both.
	listen := flag.String("listen", "127.0.0.1:80,[::1]:80", "comma-separated addresses to listen on")
	desktopRoot := flag.String("desktop-root", "/usr/desktop", "directory served as desktop.localhost")
	flag.Parse()

	handler, err := server.New(server.Config{DesktopRoot: *desktopRoot})
	if err != nil {
		log.Fatalf("dbe-server: %v", err)
	}
	srv := &http.Server{Handler: handler, ReadHeaderTimeout: 10 * time.Second}

	var listeners []net.Listener
	for _, addr := range strings.Split(*listen, ",") {
		addr = strings.TrimSpace(addr)
		if addr == "" {
			continue
		}
		l, err := net.Listen("tcp", addr)
		if err != nil {
			// e.g. IPv6 disabled: keep serving on the addresses that work.
			log.Printf("dbe-server: skipping %s: %v", addr, err)
			continue
		}
		log.Printf("dbe-server: listening on %s", l.Addr())
		listeners = append(listeners, l)
	}
	if len(listeners) == 0 {
		log.Fatal("dbe-server: no address to listen on")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errc := make(chan error, len(listeners))
	for _, l := range listeners {
		go func() { errc <- srv.Serve(l) }()
	}

	select {
	case err := <-errc:
		log.Fatalf("dbe-server: %v", err)
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("dbe-server: shutdown: %v", err)
	}
}
