package gate

import (
	"context"
	"testing"

	"gate_ws/app/internal/app"
	"gate_ws/app/internal/config"
	"gate_ws/app/internal/lib/caching"
	"gate_ws/app/internal/lib/caching/memory"
	"gate_ws/app/internal/models"
	"gate_ws/app/internal/testutil"
)

// testHub implements models.Hub for tests
type testHub struct {
	broadcasts []models.Msg
}

func (h *testHub) Run()                               {}
func (h *testHub) Register(act models.ActiveDevice)   {}
func (h *testHub) UnRegister(act models.ActiveDevice) {}
func (h *testHub) Broadcast(msg models.Msg)           { h.broadcasts = append(h.broadcasts, msg) }
func (h *testHub) Count() int                         { return len(h.broadcasts) }

// testLogger implements a minimal logging.Logger for assertions in tests

func TestSendMessage_BroadcastsAndLogs(t *testing.T) {
	logger := &testutil.TestLogger{}
	mem := memory.New()
	var cacher caching.Cacher = caching.New(mem)

	// Create a test repository with successful close
	testRepo := testutil.NewRepositoryBuilder().
		WithCloseSuccess().
		Build()

	app := app.New(context.TODO(), testRepo, cacher, &config.Config{}, logger, nil)

	h := &testHub{}
	g := New(app, h)

	msg := models.Msg{Message: "hello"}
	if err := g.SendMessage(msg); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(h.broadcasts) != 1 {
		t.Fatalf("expected 1 broadcast, got %d", len(h.broadcasts))
	}
	if h.broadcasts[0].Message != "hello" {
		t.Fatalf("unexpected message broadcasted: %v", h.broadcasts[0])
	}

	// logger should record the debug message
	found := false
	for _, m := range logger.DebugMessages {
		if m == "Sent message into hub" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected debug message 'Sent message into hub' in logger, got %v", logger.DebugMessages)
	}
}

func TestNew_ReturnsGate(t *testing.T) {
	logger := &testutil.TestLogger{}
	mem := memory.New()
	var cacher caching.Cacher = caching.New(mem)

	// Create a test repository with successful close
	testRepo := testutil.NewRepositoryBuilder().
		WithCloseSuccess().
		Build()

	app := app.New(context.TODO(), testRepo, cacher, &config.Config{}, logger, nil)

	h := &testHub{}
	g := New(app, h)

	// sanity: Send a message and ensure hub receives it — this validates that New wired fields correctly
	msg := models.Msg{Message: "sanity"}
	if err := g.SendMessage(msg); err != nil {
		t.Fatalf("SendMessage returned error: %v", err)
	}
	if len(h.broadcasts) != 1 || h.broadcasts[0].Message != "sanity" {
		t.Fatalf("New did not wire hub correctly, broadcasts=%v", h.broadcasts)
	}
}
