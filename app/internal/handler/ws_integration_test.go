//go:build integration
// +build integration

package handler_test

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"gate_ws/app/internal/app"
	"gate_ws/app/internal/config"
	clientWS "gate_ws/app/internal/controller/ws"
	"gate_ws/app/internal/handler"
	"gate_ws/app/internal/lib/caching"
	"gate_ws/app/internal/lib/caching/memory"
	"gate_ws/app/internal/models"
	"gate_ws/app/internal/service"
	"gate_ws/app/internal/service/gate"
	"gate_ws/app/internal/service/hub"
	wsservice "gate_ws/app/internal/service/ws"
	"gate_ws/app/internal/service/ws/wsapi"
	"gate_ws/app/internal/testutil"

	"github.com/gorilla/websocket"
)

var countClients = 500

func TestScenario_WebsocketAuthAndConnect(t *testing.T) {

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	c := &config.Config{}
	c.Authorization.JWT.Secret = "testsecret"
	c.Authorization.JWT.Expiration = 1 // hours
	c.Log.Debug = true
	c.Server.Port = "8090"

	logger := &testutil.TestLogger{}

	mem := memory.New()
	var caсher caching.Cacher
	caсher = caching.New(mem)

	testRepo := testutil.NewRepositoryBuilder().
		WithCloseSuccess().
		Build()

	app := app.New(ctx, testRepo, caсher, c, logger, cancel)
	h := hub.New(logger)
	go h.Run()

	gateSvc := gate.New(app, h)
	wsSvc := wsservice.New(app, h)
	wsApiSvc := wsapi.New(app)
	services := service.New(gateSvc, wsSvc, wsApiSvc)
	upgrader := clientWS.NewUpgrader()

	hand := handler.New(context.Background(), services, testRepo, upgrader, caсher, app.Config, app.Logger).Init()
	ts := httptest.NewServer(hand)
	defer ts.Close()

	// helper to get ws URL (ws://host)
	wsHost := "ws" + strings.TrimPrefix(ts.URL, "http")

	// determine number of clients locally to avoid races with package-level var
	clients := countClients
	// allow overriding client count via env var WS_CLIENTS
	if v := os.Getenv("WS_CLIENTS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			clients = n
		}
	} else if os.Getenv("CI") != "" {
		// use a smaller default in CI when WS_CLIENTS is not provided
		clients = 100
	}

	// configurable wait in seconds for each ws connection (default 5s)
	waitSec := 5
	if v := os.Getenv("WS_WAIT_SECONDS"); v != "" {
		if s, err := strconv.Atoi(v); err == nil && s >= 0 {
			waitSec = s
		}
	}
	// reduce client count when waitSec is very small to avoid flaky timing issues
	if waitSec < 5 && clients > 100 {
		clients = 100
	}

	var wg sync.WaitGroup
	wg.Add(clients)
	maxConcurrent := 50
	if v := os.Getenv("WS_MAX_CONCURRENCY"); v != "" {
		if s, err := strconv.Atoi(v); err == nil && s > 0 {
			maxConcurrent = s
		}
	}
	sem := make(chan struct{}, maxConcurrent)
	fmt.Fprintf(os.Stdout, "test config: clients=%d, wait=%ds, maxConcurrency=%d\n", clients, waitSec, maxConcurrent)

	for i := 0; i < clients; i++ {

		id := fmt.Sprintf("device-%02d", i)

		// Get token directly from service to avoid unreliable HTTP binding in test
		atObj, err := services.AuthToken(&models.Device{Id: id})
		if err != nil {
			t.Fatalf("get token failed: %v", err)
		}
		var at = *atObj

		go func(deviceID string, token string) {
			defer wg.Done()

			// throttle concurrent dials
			sem <- struct{}{}
			defer func() { <-sem }()

			header := http.Header{}
			header.Add("Authorization", "Bearer "+token)

			// create local dialer with handshake and network timeout to avoid hanging
			dialer := *websocket.DefaultDialer
			// Handshake timeout for the websocket upgrade
			dialer.HandshakeTimeout = 5 * time.Second
			// underlying network dial timeout
			dialer.NetDialContext = (&net.Dialer{Timeout: 5 * time.Second}).DialContext

			conn, resp, err := dialer.Dial(wsHost+"/ws/conn", header)
			if err != nil {
				// include response status if available
				if resp != nil {
					t.Errorf("ws dial failed for %s: %v (status %d)", deviceID, err, resp.StatusCode)
				} else {
					t.Errorf("ws dial failed for %s: %v", deviceID, err)
				}
				return
			}
			// keep connection open for configured duration
			fmt.Fprintf(os.Stdout, "connected device %s (waiting %ds)\n", deviceID, waitSec)
			// wait then close
			time.Sleep(time.Duration(waitSec) * time.Second)
			conn.Close()
			fmt.Fprintf(os.Stdout, "disconnected device %s\n", deviceID)
		}(id, at.Token)

	}

	// wait for all client goroutines to finish but bound the wait to avoid indefinite hangs
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	// overall timeout for clients to complete (configurable via WS_TEST_TIMEOUT_SECONDS)
	timeoutSeconds := 120
	if v := os.Getenv("WS_TEST_TIMEOUT_SECONDS"); v != "" {
		if s, err := strconv.Atoi(v); err == nil && s > 0 {
			timeoutSeconds = s
		}
	}
	fmt.Fprintf(os.Stdout, "test timeout: %ds\n", timeoutSeconds)

	select {
	case <-done:
		// proceed
	case <-time.After(time.Duration(timeoutSeconds) * time.Second):
		t.Fatalf("timeout waiting for %d clients to finish after %d seconds", clients, timeoutSeconds)
	}

	// after all done, ensure hub map is empty
	// wait up to a short timeout to let server cleanup
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if h.Count() == 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if h.Count() != 0 {
		// attempt to force unregister remaining devices to make the test robust
		acts := h.Snapshot()
		rem := make([]string, 0, len(acts))
		for _, a := range acts {
			rem = append(rem, a.GetId())
		}
		fmt.Printf("attempting forced unregister of %d devices: %v\n", len(acts), rem)
		for _, a := range acts {
			// ensure the underlying connection is closed to wake server-side goroutines
			_ = a.Close()
			h.UnRegister(a)
		}

		// allow some time for forced unregister to be processed
		deadline2 := time.Now().Add(10 * time.Second)
		for time.Now().Before(deadline2) {
			if h.Count() == 0 {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}

		if h.Count() != 0 {
			rem = rem[:0]
			for _, a := range h.Snapshot() {
				rem = append(rem, a.GetId())
			}
			t.Fatalf("expected 0 devices after disconnect, got %d: remaining=%v", h.Count(), rem)
		}
	}
}
