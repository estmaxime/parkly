package http_server

import (
	"context"
	"net"
	"net/http"
	"strconv"
	"testing"
	"time"

	"go.uber.org/zap"
)

func TestNewServer_AddressAndTimeouts(t *testing.T) {
	t.Parallel()
	cfg := &ServerConfig{
		Host:        "127.0.0.1",
		Port:        "9999",
		RWTimeout:   10 * time.Second,
		IdleTimeout: 60 * time.Second,
	}
	s := NewServer(cfg, http.DefaultServeMux, zap.NewNop())
	if s == nil {
		t.Fatal("NewServer returned nil")
	}
	if s.srv.Addr != "127.0.0.1:9999" {
		t.Fatalf("expected addr 127.0.0.1:9999, got %q", s.srv.Addr)
	}
	if s.srv.ReadTimeout != 10*time.Second {
		t.Fatalf("expected ReadTimeout 10s, got %v", s.srv.ReadTimeout)
	}
	if s.srv.WriteTimeout != 10*time.Second {
		t.Fatalf("expected WriteTimeout 10s, got %v", s.srv.WriteTimeout)
	}
	if s.srv.IdleTimeout != 60*time.Second {
		t.Fatalf("expected IdleTimeout 60s, got %v", s.srv.IdleTimeout)
	}
	if s.srv.ReadHeaderTimeout != 10*time.Second {
		t.Fatalf("expected ReadHeaderTimeout 10s, got %v", s.srv.ReadHeaderTimeout)
	}
}

func TestNewServer_StoresHandlerAndLogger(t *testing.T) {
	t.Parallel()
	mux := http.NewServeMux()
	logger := zap.NewNop()
	cfg := &ServerConfig{Host: "0.0.0.0", Port: "8080", RWTimeout: time.Second, IdleTimeout: time.Second}
	s := NewServer(cfg, mux, logger)
	if s.srv.Handler != mux {
		t.Fatal("handler not stored")
	}
	if s.logger != logger {
		t.Fatal("logger not stored")
	}
}

func TestServer_RunAndShutdown(t *testing.T) {
	t.Parallel()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("find free port: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	if err := ln.Close(); err != nil {
		t.Fatalf("close probe listener: %v", err)
	}

	cfg := &ServerConfig{
		Host:        "127.0.0.1",
		Port:        strconv.Itoa(port),
		RWTimeout:   5 * time.Second,
		IdleTimeout: 5 * time.Second,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/ping", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	s := NewServer(cfg, mux, zap.NewNop())

	runErr := make(chan error, 1)
	go func() { runErr <- s.Run() }()

	addr := "http://127.0.0.1:" + strconv.Itoa(port) + "/ping"
	deadline := time.Now().Add(3 * time.Second)
	for {
		resp, dialErr := http.Get(addr) //nolint:noctx
		if dialErr == nil {
			resp.Body.Close()
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("server did not start within 3s")
		}
		time.Sleep(10 * time.Millisecond)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := s.Shutdown(shutdownCtx); err != nil {
		t.Fatalf("Shutdown returned error: %v", err)
	}

	select {
	case err := <-runErr:
		if err != nil {
			t.Fatalf("Run returned unexpected error after clean shutdown: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after Shutdown")
	}
}

func TestServer_ShutdownWithoutRun(t *testing.T) {
	t.Parallel()
	cfg := &ServerConfig{
		Host:        "127.0.0.1",
		Port:        "19998",
		RWTimeout:   5 * time.Second,
		IdleTimeout: 5 * time.Second,
	}
	s := NewServer(cfg, http.DefaultServeMux, zap.NewNop())
	// http.Server.Shutdown is safe on unstarted servers.
	if err := s.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown on an unstarted server returned error: %v", err)
	}
}

func TestServer_RunHTTPPortAlreadyInUse(t *testing.T) {
	t.Parallel()
	// Hold a port so the server cannot bind.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("find port: %v", err)
	}
	defer ln.Close()
	port := strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)

	cfg := &ServerConfig{
		Host:        "127.0.0.1",
		Port:        port,
		RWTimeout:   5 * time.Second,
		IdleTimeout: 5 * time.Second,
	}
	s := NewServer(cfg, http.DefaultServeMux, zap.NewNop())
	if err := s.Run(); err == nil {
		t.Fatal("expected error when port is already in use")
	}
}
