package ws

import (
	"context"
	"errors"
	"fmt"
	"gate_ws/app/internal/app"
	"gate_ws/app/internal/config"
	"gate_ws/app/internal/lib/caching"
	"gate_ws/app/internal/lib/jwt"
	"gate_ws/app/internal/models"
	"gate_ws/app/internal/service/device"
	"time"

	"github.com/vsilchenkov/logging"

	"golang.org/x/sync/errgroup"
)

var errDisconnected = errors.New("Device disconnected")

type ws struct {
	ctx    context.Context
	hub    models.Hub
	cacher caching.Cacher
	config *config.Config
	logger logging.Logger
}

func New(app app.App, hub models.Hub) *ws {

	return &ws{
		ctx:    app.Ctx,
		hub:    hub,
		cacher: app.Cacher,
		config: app.Config,
		logger: app.Logger}
}

func (w *ws) AuthToken(device *models.Device) (*models.AuthToken, error) {

	const op = "service.ws.authToken"
	token, err := jwt.New(device.Id, w.config.Authorization.JWT.Secret, w.config.Authorization.JWT.Expiration).GenerateToken()
	if err != nil {
		mes := "couldn't get a token"
		w.logger.Error(mes,
			w.logger.Op(op),
			w.logger.Err(err))
		return nil, errors.New(mes)
	}

	key := keyCacheByDeviceID(device.Id)
	w.cacher.Set(w.ctx, key, device, time.Duration(w.config.Authorization.JWT.Expiration+1)*time.Hour)
	w.logger.Debug("Added cache from device id",
		w.logger.Op(op),
		w.logger.Str("key", key))

	at := models.AuthToken{
		Token: token,
	}

	return &at, nil
}

func (w *ws) Connection(id string, conn models.Conn) error {

	const op = "service.ws.connection"
	defer conn.Close()

	dvc := &models.Device{}

	key := keyCacheByDeviceID(id)
	found, err := w.cacher.Get(w.ctx, key, dvc)
	if !found {
		if err != nil {
			t := "error getting value from the cache"
			w.logger.Error(t,
				w.logger.Op(op),
				w.logger.Str("key", key),
				w.logger.Err(err))
			return errors.New(t)
		}
	}

	act := device.NewActiveDevice(w.ctx, dvc, conn, w.logger)

	w.hub.Register(act)
	w.logger.Debug("New connection",
		w.logger.Str("id", dvc.Id))

	err = w.Go(act)
	return err
}

func (w *ws) Go(act models.ActiveDevice) error {

	g, ctx := errgroup.WithContext(w.ctx)

	g.Go(func() error {
		readTimeout := time.Duration(w.config.WebSocket.Expiration) * time.Minute
		return act.ReadMessage(ctx, readTimeout)
	})

	g.Go(func() error {
		return act.WriteMessage(ctx)
	})

	err := g.Wait()

	if err == context.Canceled {
		w.logger.Debug("Device context cancelled",
			w.logger.Str("id", act.GetId()))
		return nil
	}

	w.hub.UnRegister(act)

	if err != nil {
		w.logger.Debug("Device disconnected",
			w.logger.Str("id", act.GetId()))
	}

	return nil

}


func keyCacheByDeviceID(id string) string {
	return fmt.Sprintf("gate_ws:auth:token:%s", id)
}

