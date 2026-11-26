// SPDX-License-Identifier: GPL-2.0-or-later

package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRouting(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("desktop page"), 0o644); err != nil {
		t.Fatal(err)
	}
	h, err := New(Config{DesktopRoot: dir})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Close() })

	tests := []struct {
		host, path string
		status     int
		body       string
	}{
		{"desktop.localhost", "/", http.StatusOK, "desktop page"},
		{"DESKTOP.localhost.:80", "/", http.StatusOK, "desktop page"},
		{"app.localhost", "/calculator", http.StatusNotImplemented, "Application Service"},
		{"localhost", "/", http.StatusMisdirectedRequest, ""},
		{"attacker.example", "/", http.StatusMisdirectedRequest, ""},
		{"desktop.localhost", "/missing.html", http.StatusNotFound, ""},
	}
	for _, tt := range tests {
		req := httptest.NewRequest(http.MethodGet, "http://"+tt.host+tt.path, nil)
		req.Host = tt.host
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != tt.status {
			t.Errorf("%s%s: status %d, want %d", tt.host, tt.path, rec.Code, tt.status)
		}
		if !strings.Contains(rec.Body.String(), tt.body) {
			t.Errorf("%s%s: body %q does not contain %q", tt.host, tt.path, rec.Body.String(), tt.body)
		}
	}
}

func TestDesktopRootEscape(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "desktop")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(parent, "secret"), []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	h, err := New(Config{DesktopRoot: root})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Close() })

	req := httptest.NewRequest(http.MethodGet, "http://desktop.localhost/", nil)
	req.URL.Path = "/../secret"
	req.Host = "desktop.localhost"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if strings.Contains(rec.Body.String(), "secret") {
		t.Fatalf("served a file outside the desktop root (status %d)", rec.Code)
	}
}

func TestMissingDesktopRoot(t *testing.T) {
	if _, err := New(Config{DesktopRoot: filepath.Join(t.TempDir(), "nope")}); err == nil {
		t.Fatal("expected an error for a missing desktop root")
	}
}
