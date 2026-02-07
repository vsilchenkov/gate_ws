package hub_test

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"gate_ws/app/internal/models"
	"gate_ws/app/internal/service/hub"
	"gate_ws/app/internal/testutil"	
)

func TestHub_Add(t *testing.T) {
	logger := &testutil.TestLogger{}
	h := hub.New(logger)
	go h.Run()
	ds := &testutil.TestActiveDevice{Id: "dev-1"}
	h.Register(ds)

	deadline := time.Now().Add(200 * time.Millisecond)
	var got models.ActiveDevice
	var ok bool
	for time.Now().Before(deadline) {
		got, ok = h.Devices["dev-1"]
		if ok {
			break
		}
		time.Sleep(1 * time.Millisecond)
	}
	if !ok {
		t.Fatalf("device not found after Add")
	}
	gotPtr, okCast := got.(*testutil.TestActiveDevice)
	if !okCast || gotPtr != ds {
		t.Fatalf("device pointer mismatch: got %p want %p", got, ds)
	}
}

func TestHub_Delete(t *testing.T) {
	logger := &testutil.TestLogger{}
	h := hub.New(logger)
	go h.Run()
	act := &testutil.TestActiveDevice{Id: "dev-1"}
	h.Register(act)
	h.UnRegister(act)

	if _, ok := h.Devices["dev-1"]; ok {
		t.Fatalf("device still present after Delete")
	}
}

func TestHub_Concurrent(t *testing.T) {
	logger := &testutil.TestLogger{}
	h := hub.New(logger)
	go h.Run()
	const n = 200
	var wg sync.WaitGroup

	wg.Add(n)
	for i := 0; i < n; i++ {
		i := i
		go func() {
			defer wg.Done()
			id := fmt.Sprintf("dev-%d", i)
			act := &testutil.TestActiveDevice{Id: id}
			h.Register(act)
		}()
	}
	wg.Wait()

	// Wait for all registers to be processed
	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if len(h.Devices) == n {
			break
		}
		time.Sleep(1 * time.Millisecond)
	}

	if len(h.Devices) != n {
		t.Fatalf("expected %d hub, got %d", n, len(h.Devices))
	}

	wg.Add(n)
	for i := 0; i < n; i++ {
		i := i
		go func() {
			defer wg.Done()
			id := fmt.Sprintf("dev-%d", i)
			act := &testutil.TestActiveDevice{Id: id}
			h.UnRegister(act)
		}()
	}
	wg.Wait()

	// Wait until all unregisters processed
	deadline = time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if len(h.Devices) == 0 {
			break
		}
		time.Sleep(1 * time.Millisecond)
	}

	if len(h.Devices) != 0 {
		t.Fatalf("expected 0 hub after delete, got %d", len(h.Devices))
	}
}
