// SPDX-License-Identifier: GPL-2.0-or-later

// Package server routes requests for DBE's internal *.localhost domains to their services.
package server

import (
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
)

// Domain is the suffix every internal DBE host lives under.
const Domain = "localhost"

// Config holds the paths the services read from.
type Config struct {
	// DesktopRoot is the directory served as desktop.localhost (normally /usr/desktop).
	DesktopRoot string
}

// Server is the handler for all internal hosts. Requests for any other Host are
// rejected, so a site that rebinds its own name to 127.0.0.1 cannot reach DBE services.
type Server struct {
	http.Handler
	root *os.Root
}

// Close releases the directory handles the services hold.
func (s *Server) Close() error { return s.root.Close() }

// New opens the service directories named in cfg and returns the server.
func New(cfg Config) (*Server, error) {
	root, err := os.OpenRoot(cfg.DesktopRoot)
	if err != nil {
		return nil, fmt.Errorf("desktop root: %w", err)
	}

	hosts := map[string]http.Handler{
		"desktop": http.FileServerFS(root.FS()),
		"app":     notImplemented("Application Service"),
		"file":    notImplemented("File Service"),
		"config":  notImplemented("Configuration Service"),
		"shell":   notImplemented("Shell Service"),
	}
	byHost := make(map[string]http.Handler, len(hosts))
	for name, h := range hosts {
		byHost[name+"."+Domain] = h
	}

	route := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h, ok := byHost[hostname(r.Host)]
		if !ok {
			http.Error(w, "unknown host", http.StatusMisdirectedRequest)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		h.ServeHTTP(w, r)
	})
	return &Server{Handler: route, root: root}, nil
}

// hostname returns the lower-cased host of a Host header without port or trailing dot.
func hostname(hostport string) string {
	host := hostport
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		host = h
	}
	return strings.TrimSuffix(strings.ToLower(host), ".")
}

func notImplemented(service string) http.Handler {
	name := html.EscapeString(service)
	body := "<!doctype html><meta charset=utf-8><title>" + name + "</title>" +
		"<p>" + name + " is not implemented yet.</p>" +
		`<p><a href="http://desktop.` + Domain + `/">Back to desktop</a></p>`
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusNotImplemented)
		io.WriteString(w, body)
	})
}
