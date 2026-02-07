package device

import (
	"context"
	"gate_ws/app/internal/models"
	"gate_ws/app/internal/lib/logging"
	"time"

	"github.com/gorilla/websocket"
	
)

type ActiveDevice struct {
	*models.Device
	ctx       context.Context
	Conn      models.Conn
	Broadcast chan []byte
	logger    logging.Logger
}

func NewActiveDevice(ctx context.Context, d *models.Device, conn models.Conn, logger logging.Logger) *ActiveDevice {

	return &ActiveDevice{
		ctx:       ctx,
		Device:    d,
		Conn:      conn,
		Broadcast: make(chan []byte, 10),
		logger:    logger,
	}
}

func (a *ActiveDevice) GetId() string {
	return a.Id
}

func (a *ActiveDevice) GetCity() models.City {
	return a.City
}

func (a *ActiveDevice) GetBranche() models.Branche {
	return a.Branche
}

func (a *ActiveDevice) GetEmployee() models.Employee {
	return a.Employee
}

func (a *ActiveDevice) GetDataFilterByDevice(act models.ActiveDevice) models.FilterDevices {
	return act
}

func (a *ActiveDevice) ReadMessage(ctx context.Context, readTimeout time.Duration) error {

	errCh := make(chan error, 1)
	msgCh := make(chan []byte, 10)

	go func() {
		defer close(msgCh)

		for {

			a.Conn.SetReadDeadline(time.Now().Add(readTimeout))
			_, p, err := a.Conn.ReadMessage()
			if err != nil {
				errCh <- err
				return
			}

			select {
			case msgCh <- p:
			case <-ctx.Done():
				return
			}
		}
	}()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-errCh:
			return err
		case p, ok := <-msgCh:
			if !ok {
				return nil
			}
			mes := string(p)
			a.logger.Debug("Receiving message",
				a.logger.Str("mes", mes),
				a.logger.Str("id", a.Id))

		}
	}

}

func (a *ActiveDevice) WriteMessage(ctx context.Context) error {

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case b, ok := <-a.Broadcast:
			if !ok {
				return nil
			}
			err := a.Conn.WriteMessage(websocket.TextMessage, b)
			if err != nil {
				return err
			}
		}
	}
}

func (a *ActiveDevice) SendMessage(msg models.Msg) error {

	const op = "device.ActiveDevice.SendMessage"

	a.Broadcast <- []byte(msg.Message)

	a.logger.Debug("Device sent message into broadcast",
		a.logger.Str("Id", a.GetId()),
		a.logger.Str("Message", msg.Message),
		a.logger.Op(op))

	return nil
}

func (a *ActiveDevice) Close() error {
	return a.Conn.Close()
}
