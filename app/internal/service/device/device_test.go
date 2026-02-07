package device

import (
	"context"
	"errors"
	"testing"
	"time"

	"gate_ws/app/internal/models"
	"gate_ws/app/internal/testutil"
)

// testConn is a test double for models.Conn
type testConn struct {
	readCh  chan []byte
	writeCh chan []byte
	readErr error
	closed  bool
}

func (c *testConn) ReadMessage() (int, []byte, error) {
	p, ok := <-c.readCh
	if !ok {
		if c.readErr != nil {
			return 0, nil, c.readErr
		}
		return 0, nil, errors.New("read closed")
	}
	return 1, p, nil
}

func (c *testConn) WriteMessage(messageType int, data []byte) error {
	if c.closed {
		return errors.New("closed")
	}
	c.writeCh <- data
	return nil
}

func (c *testConn) SetReadDeadline(t time.Time) error { return nil }

func (c *testConn) Close() error {
	if c.closed {
		return nil
	}
	c.closed = true
	close(c.readCh)
	close(c.writeCh)
	return nil
}

func TestNewActiveDevice_Getters(t *testing.T) {
	logger := &testutil.TestLogger{}
	conn := &testConn{readCh: make(chan []byte, 1), writeCh: make(chan []byte, 1)}
	d := &models.Device{Id: "dev-1", City: models.City{Id: "city-1"}, Branche: models.Branche{Id: "b-1"}, Employee: models.Employee{Id: "e-1"}}
	ad := NewActiveDevice(context.TODO(), d, conn, logger)

	if ad.GetId() != "dev-1" {
		t.Fatalf("GetId returned %s", ad.GetId())
	}
	if ad.GetCity().Id != "city-1" {
		t.Fatalf("GetCity returned %+v", ad.GetCity())
	}
	if ad.GetBranche().Id != "b-1" {
		t.Fatalf("GetBranche returned %+v", ad.GetBranche())
	}
	if ad.GetEmployee().Id != "e-1" {
		t.Fatalf("GetEmployee returned %+v", ad.GetEmployee())
	}

	// GetDataFilterByDevice should return the passed ActiveDevice
	if got := ad.GetDataFilterByDevice(ad); got.GetId() != ad.GetId() {
		t.Fatalf("GetDataFilterByDevice returned unexpected: %v", got)
	}
}

func TestReadMessage_ReceivesAndLogs(t *testing.T) {
	logger := &testutil.TestLogger{}
	conn := &testConn{readCh: make(chan []byte, 2), writeCh: make(chan []byte, 2), readErr: errors.New("eof")}
	d := &models.Device{Id: "dev-1"}
	ad := NewActiveDevice(context.TODO(), d, conn, logger)

	// send two messages then make ReadMessage return an error
	conn.readCh <- []byte("hello")
	conn.readCh <- []byte("world")
	// close readCh to simulate EOF on next read
	close(conn.readCh)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err := ad.ReadMessage(ctx, 500*time.Millisecond)
	if err == nil {
		// ReadMessage may return nil when msgCh closed; allow nil or a readErr
		// ensure we've seen logged messages
		if len(logger.DebugMessages) != 2 {
			t.Fatalf("expected 2 debug messages, got %d", len(logger.DebugMessages))
		}
	} else {
		// if returned error, ensure it's from conn (e.g., eof)
		if err.Error() != "eof" && err.Error() != "read closed" {
			t.Fatalf("unexpected error from ReadMessage: %v", err)
		}
	}

	// check logger recorded messages
	if len(logger.DebugMessages) < 1 {
		t.Fatalf("expected messages logged, got none")
	}
}

func TestWriteMessage_WritesToConnAndStopsOnClose(t *testing.T) {
	logger := &testutil.TestLogger{}
	conn := &testConn{readCh: make(chan []byte, 1), writeCh: make(chan []byte, 2)}
	d := &models.Device{Id: "dev-1"}
	ad := NewActiveDevice(context.TODO(), d, conn, logger)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// start writer
	done := make(chan error, 1)
	go func() {
		done <- ad.WriteMessage(ctx)
	}()

	// send a message into broadcast and expect it on conn.writeCh
	ad.Broadcast <- []byte("payload")
	time.Sleep(20 * time.Millisecond)

	select {
	case w := <-conn.writeCh:
		if string(w) != "payload" {
			t.Fatalf("unexpected written payload: %s", string(w))
		}
	default:
		t.Fatal("expected payload written to conn")
	}

	// close broadcast and ensure writer finishes
	close(ad.Broadcast)

	select {
	case err := <-done:
		if err != nil && err != context.Canceled {
			t.Fatalf("WriteMessage finished with unexpected error: %v", err)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("WriteMessage did not return after closing broadcast")
	}
}

func TestSendMessage_PushesToBroadcastAndLogs(t *testing.T) {
	logger := &testutil.TestLogger{}
	conn := &testConn{readCh: make(chan []byte, 1), writeCh: make(chan []byte, 1)}
	d := &models.Device{Id: "dev-1"}
	ad := NewActiveDevice(context.TODO(), d, conn, logger)

	msg := models.Msg{Message: "hi"}
	if err := ad.SendMessage(msg); err != nil {
		t.Fatalf("SendMessage error: %v", err)
	}

	select {
	case b := <-ad.Broadcast:
		if string(b) != "hi" {
			t.Fatalf("broadcast contained unexpected data: %s", string(b))
		}
	default:
		t.Fatal("expected message in broadcast channel")
	}

	// ensure logger recorded debug message
	found := false
	for _, m := range logger.DebugMessages {
		if m == "Device sent message into broadcast" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected debug log for SendMessage, got %v", logger.DebugMessages)
	}
}

func TestClose_ClosesConn(t *testing.T) {
	conn := &testConn{readCh: make(chan []byte, 1), writeCh: make(chan []byte, 1)}
	d := &models.Device{Id: "dev-1"}
	ad := NewActiveDevice(context.TODO(), d, conn, &testutil.TestLogger{})

	if err := ad.Close(); err != nil {
		t.Fatalf("Close returned error: %v", err)
	}
	if !conn.closed {
		t.Fatalf("expected conn to be closed")
	}
}
