// DS4 Tray Icon - desktop tray icon for ds4-server status monitoring.
//
// Connects to the ds4-server's /status endpoint and displays animated
// colored icons indicating what the server is doing.
package main

import (
	"fmt"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/getlantern/systray"
)

// Default server URL.
const defaultServerURL = "http://127.0.0.1:8080"

// Polling intervals.
const (
	statusPollInterval = 500 * time.Millisecond
	iconUpdateInterval = 200 * time.Millisecond
)

// Current state tracking.
var (
	serverURL       = defaultServerURL
	currentState    = "idle"
	currentDetail   = "connecting"
	currentThinking = false
	pulseTime       float64
	appRunning      = true
	lastStatus      *ServerStatus
	statusMu        sync.Mutex
)

func main() {
	// Allow overriding server URL via environment variable.
	if envURL := os.Getenv("DS4_SERVER_URL"); envURL != "" {
		serverURL = envURL
	}
	// Allow overriding via command-line arg: positional URL or -url flag.
	for _, arg := range os.Args[1:] {
		if strings.HasPrefix(arg, "http://") || strings.HasPrefix(arg, "https://") {
			serverURL = arg
		}
	}
	// Check for -url <value> syntax.
	for i := 1; i < len(os.Args)-1; i++ {
		if os.Args[i] == "-url" {
			serverURL = os.Args[i+1]
			break
		}
	}

	systray.Run(onReady, onExit)
}

func onReady() {
	// Set initial icon (connecting).
	setIconSafe(generateIcon("idle", 0.5, false))
	systray.SetTooltip("DS4 Server - connecting...")

	// Add menu items.
	statusItem := systray.AddMenuItem("Status: connecting...", "Current server status")
	systray.AddSeparator()
	quitItem := systray.AddMenuItem("Quit", "Quit the application")

	// Start background goroutines.
	go pollLoop(statusItem)
	go animateLoop()
	go func() {
		for range quitItem.ClickedCh {
			systray.Quit()
			return
		}
	}()

	// Handle OS signals for graceful shutdown.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	systray.Quit()
}

func onExit() {
	appRunning = false
}

// pollLoop periodically fetches server status and updates the tray state.
func pollLoop(statusItem *systray.MenuItem) {
	for appRunning {
		status, err := pollServerStatus(serverURL + "/status")
		statusMu.Lock()
		if err != nil {
			// Connection error - show idle/disconnected state.
			currentState = "idle"
			currentDetail = fmt.Sprintf("disconnected: %v", err)
			currentThinking = false
			lastStatus = nil
			statusItem.SetTitle("Status: disconnected")
			systray.SetTooltip("DS4 Server - " + currentDetail)
		} else {
			lastStatus = status
			currentState = status.State
			currentDetail = status.Detail
			currentThinking = status.State == "thinking"
			statusItem.SetTitle("Status: " + status.State + " (" + status.Detail + ")")
			tooltip := fmt.Sprintf("DS4 Server [%s]\n%s\nModel: %s\nSince: %.1fs",
				status.State, status.Detail, status.Model, status.Uptime)
			systray.SetTooltip(tooltip)
		}
		statusMu.Unlock()
		time.Sleep(statusPollInterval)
	}
}

// setIconSafe sets the tray icon and ignores benign errors (e.g. Windows
// icon-format quirks that don't prevent the app from working).
func setIconSafe(data []byte) {
	systray.SetIcon(data)
}

// animateLoop periodically updates the tray icon with pulsing animation.
func animateLoop() {
	t0 := time.Now()
	for appRunning {
		elapsed := time.Since(t0).Seconds()

		statusMu.Lock()
		state := currentState
		thinking := currentThinking
		statusMu.Unlock()

		// Compute pulse factor.
		var pulse float64
		if state == "idle" {
			pulse = 0 // no pulse for idle
		} else {
			pulse = pulseFactor(elapsed, 3.0)
		}

		icon := generateIcon(state, pulse, thinking)
		setIconSafe(icon)

		time.Sleep(iconUpdateInterval)
	}
}
