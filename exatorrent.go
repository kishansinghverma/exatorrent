package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/varbhat/exatorrent/internal/core"
	"github.com/varbhat/exatorrent/internal/web"
)

func main() {
	if err := run(); err != nil {
		core.Err.Println("Server shutdown failed:", err)
		os.Exit(1)
	}
}

func run() error {
	signalCtx, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	defer stopSignals()

	core.Initialize()
	http.HandleFunc("/api/socket", core.SocketAPI)
	http.HandleFunc("/api/auth", core.AuthCheck)
	http.HandleFunc("/api/logout", core.AuthLogout)
	http.HandleFunc("/api/stream/", core.StreamFile)
	http.HandleFunc("/api/torrent/", core.TorrentServe)
	http.Handle("/", web.FrontEndHandler)

	var listener net.Listener
	var err error
	if core.Flagconfig.UnixSocket != "" {
		listener, err = net.Listen("unix", core.Flagconfig.UnixSocket)
		core.Info.Println("Starting server at Path (Unix Socket)", core.Flagconfig.UnixSocket)
	} else {
		listener, err = net.Listen("tcp", core.Flagconfig.ListenAddress)
		core.Info.Println("Starting server on", core.Flagconfig.ListenAddress)
	}
	if err != nil {
		core.BeginShutdown()
		core.CloseWebSocketsAndWait()
		return errors.Join(err, core.Shutdown())
	}

	server := &http.Server{Handler: http.DefaultServeMux}
	serveErr := make(chan error, 1)
	go func() {
		if core.Flagconfig.TLSCertPath != "" && core.Flagconfig.TLSKeyPath != "" {
			core.Info.Println("Serving HTTPS with TLS certificate", core.Flagconfig.TLSCertPath, "and key", core.Flagconfig.TLSKeyPath)
			serveErr <- server.ServeTLS(listener, core.Flagconfig.TLSCertPath, core.Flagconfig.TLSKeyPath)
			return
		}
		serveErr <- server.Serve(listener)
	}()

	var runErr error
	select {
	case <-signalCtx.Done():
		core.Info.Println("Shutdown signal received")
	case err := <-serveErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			runErr = err
		}
	}

	core.BeginShutdown()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	if err := server.Shutdown(shutdownCtx); err != nil {
		core.Warn.Println("Graceful HTTP shutdown failed:", err)
		if closeErr := server.Close(); closeErr != nil {
			runErr = errors.Join(runErr, closeErr)
		}
		runErr = errors.Join(runErr, err)
	}
	cancel()

	if err := core.PrepareShutdown(); err != nil {
		runErr = errors.Join(runErr, err)
	}
	core.CloseWebSocketsAndWait()
	if err := core.Shutdown(); err != nil {
		runErr = errors.Join(runErr, err)
	}
	return runErr
}
