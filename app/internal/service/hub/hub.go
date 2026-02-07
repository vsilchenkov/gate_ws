package hub

import (
	"fmt"
	"gate_ws/app/internal/models"
	"github.com/vsilchenkov/logging"
	"sync"
	"time"

	
)

type Hub struct {
	Devices    map[string]models.ActiveDevice
	mu         sync.RWMutex
	register   chan (models.ActiveDevice)
	unregister chan (models.ActiveDevice)
	broadcast  chan (models.Msg)
	logger     logging.Logger
}

func New(logger logging.Logger) *Hub {

	return &Hub{
		Devices:    make(map[string]models.ActiveDevice),
		register:   make(chan models.ActiveDevice, 1024),
		unregister: make(chan models.ActiveDevice, 1024),
		broadcast:  make(chan models.Msg, 1024),
		logger:     logger,
	}

}

func (h *Hub) Run() {

	for {
		select {
		case act := <-h.register:
			h.add(act)
		case act := <-h.unregister:
			start := time.Now()
			h.mu.RLock()
			_, existed := h.Devices[act.GetId()]
			h.mu.RUnlock()

			h.logger.Debug("Hub received unregister",
				h.logger.Str("Id", act.GetId()),
				h.logger.Str("Existed", fmt.Sprintf("%t", existed)),
				h.logger.Str("Start", start.Format(time.RFC3339Nano)))

			// attempt close then delete; log around the operations to help debug races
			_ = act.Close()

			h.delete(act)
			elapsed := time.Since(start)
			remaining := h.Count()
			h.logger.Debug("Hub finished processing unregister",
				h.logger.Str("Id", act.GetId()),
				h.logger.Str("Elapsed", elapsed.String()),
				h.logger.Str("Remaining", fmt.Sprintf("%d", remaining)))
		case msg := <-h.broadcast:
			h.SendMessage(msg)
		}

	}
}

func (h *Hub) SendMessage(msg models.Msg) {

	const op = "hub.Hub.SendMessage"

	var devices map[string]models.ActiveDevice
	if msg.RecipientsIsEmpty() {
		devices = h.Devices
	} else {

		devices = make(map[string]models.ActiveDevice)

		c1 := devicesByFilter(msg.Recipients.Citys, h.Devices)
		c2 := devicesByFilter(msg.Recipients.Branches, h.Devices)
		c3 := devicesByFilter(msg.Recipients.Employees, h.Devices)
		c4 := devicesByFilter(msg.Recipients.Devices, h.Devices)

		merged := mergeDevices(c1, c2, c3, c4)
		for v := range merged {
			for _, act := range v {
				devices[act.GetId()] = act
			}
		}
	}

	for _, device := range devices {

		device.SendMessage(msg)

		h.logger.Debug("Hub broadcasted message to device",
			h.logger.Str("Id", device.GetId()),
			h.logger.Str("Message", msg.Message),
			h.logger.Op(op))
	}
}

func (h *Hub) Register(act models.ActiveDevice) {
	h.register <- act
}

func (h *Hub) UnRegister(act models.ActiveDevice) {
	h.unregister <- act
}

func (h *Hub) Broadcast(msg models.Msg) {
	h.broadcast <- msg
}

func (h *Hub) Count() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.Devices)
}

func (h *Hub) Snapshot() []models.ActiveDevice {
	h.mu.RLock()
	defer h.mu.RUnlock()
	acts := make([]models.ActiveDevice, 0, len(h.Devices))
	for _, a := range h.Devices {
		acts = append(acts, a)
	}
	return acts
}

func (h *Hub) add(act models.ActiveDevice) {

	h.mu.Lock()
	h.Devices[act.GetId()] = act
	h.mu.Unlock()

	h.logger.Debug("Hub registered device",
		h.logger.Str("Id", act.GetId()))

}

func (h *Hub) delete(act models.ActiveDevice) {

	h.mu.Lock()
	delete(h.Devices, act.GetId())
	h.mu.Unlock()

	h.logger.Debug("Hub unregistered device",
		h.logger.Str("Id", act.GetId()))

}