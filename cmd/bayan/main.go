package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/Mido191020/bayan/internal/agy"
	"github.com/Mido191020/bayan/internal/server"
)

const version = "v0.1.0"

func main() {
	var (
		port        int
		agyDir      string
		convID      string
		convShort   string
		useBrowser  bool
		noOpen      bool
		keepAlive   bool
		showVersion bool
	)

	flag.IntVar(&port, "port", 0, "Localhost port to bind (0 selects an available port)")
	flag.StringVar(&agyDir, "agy-dir", "", "Path to Antigravity CLI data directory (defaults to ~/.gemini/antigravity-cli)")
	flag.StringVar(&convID, "conversation", "", "Initial conversation ID to open")
	flag.StringVar(&convShort, "c", "", "Short alias for --conversation")
	flag.BoolVar(&useBrowser, "browser", false, "Open in default web browser tab instead of chromeless Edge app window")
	flag.BoolVar(&noOpen, "no-open", false, "Start localhost server without opening a window")
	flag.BoolVar(&keepAlive, "keep-alive", false, "Keep server running after UI windows are closed")
	flag.BoolVar(&showVersion, "version", false, "Print version and exit")
	flag.Parse()

	if showVersion {
		fmt.Printf("bayan %s\n", version)
		return
	}

	if convID == "" && convShort != "" {
		convID = convShort
	}
	if convID != "" && !agy.IsValidConversationID(convID) {
		fmt.Fprintf(os.Stderr, "error: invalid conversation id %q\n", convID)
		os.Exit(1)
	}

	if agyDir == "" {
		var err error
		agyDir, err = agy.DefaultDir()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error resolving home directory: %v\n", err)
			os.Exit(1)
		}
	}

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		fmt.Fprintf(os.Stderr, "error listening on 127.0.0.1:%d: %v\n", port, err)
		os.Exit(1)
	}
	actualPort := ln.Addr().(*net.TCPAddr).Port
	url := fmt.Sprintf("http://127.0.0.1:%d", actualPort)

	ctx, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()

	autoExit := !noOpen && !keepAlive
	srv, err := server.New(server.Config{
		AGYDir:              agyDir,
		InitialConversation: convID,
		Version:             version,
		AutoExitOnClose:     autoExit,
		ShutdownFn:          stopSignals,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error initializing server: %v\n", err)
		os.Exit(1)
	}

	httpServer := &http.Server{
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	sessions, activeID, _ := agy.DiscoverSessions(agyDir, 60)

	fmt.Printf("bayan %s — Live RTL Companion for Antigravity CLI (AGY)\n", version)
	fmt.Printf("URL:      %s\n", url)
	fmt.Printf("AGY Dir:  %s (read-only)\n", agyDir)
	fmt.Printf("Sessions: %d discovered", len(sessions))
	if activeID != "" {
		fmt.Printf(" (latest: %s)", activeID)
	}
	fmt.Println()
	if autoExit {
		fmt.Println("Press Ctrl+C to stop (or close the app window).")
	} else {
		fmt.Println("Press Ctrl+C to stop.")
	}

	serverErrCh := make(chan error, 1)
	go func() {
		if err := httpServer.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrCh <- err
		}
		close(serverErrCh)
	}()

	if !noOpen {
		if err := launchUI(url, useBrowser); err != nil {
			fmt.Fprintf(os.Stderr, "warning: could not launch UI window automatically (%v)\n", err)
			fmt.Fprintf(os.Stderr, "open this URL manually: %s\n", url)
		}
	}

	select {
	case <-ctx.Done():
	case err := <-serverErrCh:
		if err != nil {
			fmt.Fprintf(os.Stderr, "server error: %v\n", err)
			os.Exit(1)
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(shutdownCtx)
}

func launchUI(url string, forceBrowser bool) error {
	if runtime.GOOS == "windows" && !forceBrowser {
		if edgePath := findEdgeExecutable(); edgePath != "" {
			cmd := exec.Command(edgePath, "--app="+url, "--window-size=920,980")
			if err := cmd.Start(); err == nil {
				return nil
			}
		}
	}

	switch runtime.GOOS {
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		return exec.Command("open", url).Start()
	default:
		return exec.Command("xdg-open", url).Start()
	}
}

func findEdgeExecutable() string {
	if p, err := exec.LookPath("msedge"); err == nil {
		return p
	}
	candidates := []string{
		`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`,
		`C:\Program Files\Microsoft\Edge\Application\msedge.exe`,
	}
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			return c
		}
	}
	return ""
}
