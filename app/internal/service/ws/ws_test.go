package ws

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"gate_ws/app/internal/app"
	"gate_ws/app/internal/config"
	"gate_ws/app/internal/lib/caching"
	"gate_ws/app/internal/lib/caching/memory"
	"gate_ws/app/internal/models"
	"gate_ws/app/internal/testutil"
)

func TestAuthToken_ReturnsValidToken(t *testing.T) {

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg := &config.Config{}
	cfg.Authorization.JWT.Secret = "testsecret"
	cfg.Authorization.JWT.Expiration = 24

	logger := &testutil.TestLogger{}

	mem := memory.New()
	var caсher caching.Cacher
	caсher = caching.New(mem)

	testRepo := testutil.NewRepositoryBuilder().
		WithCloseSuccess().
		Build()

	app := app.New(ctx, testRepo, caсher, cfg, logger, cancel)
	s := New(app, nil)

	dev := &models.Device{Id: "device-123"}
	at, err := s.AuthToken(dev)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if at == nil || at.Token == "" {
		t.Fatalf("expected a token, got empty")
	}

	// Basic JWT structure: header.payload.signature
	parts := strings.Split(at.Token, ".")
	if len(parts) != 3 {
		t.Fatalf("token has invalid format: %q", at.Token)
	}

	// Decode payload and assert "sub" claim equals device id
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatalf("failed to decode payload: %v", err)
	}

	var claims map[string]interface{}
	if err := json.Unmarshal(payload, &claims); err != nil {
		t.Fatalf("failed to unmarshal payload: %v", err)
	}

	sub, ok := claims["sub"].(string)
	if !ok || sub != dev.Id {
		t.Fatalf("unexpected sub claim: got %v, want %v", claims["sub"], dev.Id)
	}
}

// mockHub implements models.Hub for tests
type mockHub struct {
	added   []models.ActiveDevice
	deleted []models.ActiveDevice
}

func (m *mockHub) Run()                              {}
func (m *mockHub) Register(cl models.ActiveDevice)   { m.added = append(m.added, cl) }
func (m *mockHub) UnRegister(cl models.ActiveDevice) { m.deleted = append(m.deleted, cl) }
func (m *mockHub) Broadcast(msg models.Msg)          {}
func (m *mockHub) Count() int                        { return len(m.added) }

// errConn returns an error on ReadMessage
type errConn struct {
	closed bool
}

func (c *errConn) ReadMessage() (int, []byte, error)               { return 0, nil, errors.New("read error") }
func (c *errConn) WriteMessage(messageType int, data []byte) error { return nil }
func (c *errConn) SetReadDeadline(t time.Time) error               { return nil }
func (c *errConn) Close() error                                    { c.closed = true; return nil }

func TestConnection_ReadError_DeletesDevice(t *testing.T) {

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg := &config.Config{}
	logger := &testutil.TestLogger{}

	mem := memory.New()
	var caсher caching.Cacher
	caсher = caching.New(mem)

	caсher.Set(ctx, "auth:token:dev-1", &models.Device{Id: "dev-1"}, time.Hour)

	testRepo := testutil.NewRepositoryBuilder().
		WithCloseSuccess().
		Build()

	app := app.New(ctx, testRepo, caсher, cfg, logger, cancel)

	md := &mockHub{}
	s := New(app, md)

	conn := &errConn{}
	id := "dev-1"

	if err := s.Connection(id, conn); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Add should be called once, Delete should be called once
	if len(md.added) != 1 {
		t.Fatalf("expected Add called once, got %d", len(md.added))
	}
	if len(md.deleted) != 1 {
		t.Fatalf("expected Delete called once, got %d", len(md.deleted))
	}
	if !conn.closed {
		t.Fatalf("expected conn.Close to be called")
	}
}

// closeConn records Close being called
type closeConn struct {
	closed bool
}

func (c *closeConn) ReadMessage() (int, []byte, error)               { return 0, nil, nil }
func (c *closeConn) WriteMessage(messageType int, data []byte) error { return nil }
func (c *closeConn) SetReadDeadline(t time.Time) error               { return nil }
func (c *closeConn) Close() error                                    { c.closed = true; return nil }

func TestConnection_ContextDone_ClosesConnWithoutDelete(t *testing.T) {

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	cfg := &config.Config{}
	logger := &testutil.TestLogger{}

	id := "dev-2"

	mem := memory.New()
	var caсher caching.Cacher
	caсher = caching.New(mem)
	caсher.Set(context.Background(), "auth:token:dev-2", &models.Device{Id: "dev-2"}, time.Hour)

	testRepo := testutil.NewRepositoryBuilder().
		WithCloseSuccess().
		Build()

	app := app.New(ctx, testRepo, caсher, cfg, logger, cancel)

	md := &mockHub{}
	s := New(app, md)

	conn := &closeConn{}

	if err := s.Connection(id, conn); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(md.added) != 1 {
		t.Fatalf("expected Add called once, got %d", len(md.added))
	}
	if len(md.deleted) != 0 {
		t.Fatalf("expected Delete not called, got %d", len(md.deleted))
	}
	if !conn.closed {
		t.Fatalf("expected conn.Close to be called")
	}
}
