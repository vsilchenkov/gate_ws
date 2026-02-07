package wsapi

import (
	"context"
	"errors"
	"fmt"
	"gate_ws/app/internal/app"
	"gate_ws/app/internal/config"
	"gate_ws/app/internal/lib/caching"
	"gate_ws/app/internal/lib/logging"
	"time"
)

type wsApi struct {
	ctx    context.Context
	cacher caching.Cacher
	config *config.Config
	logger logging.Logger
}

func New(app app.App) *wsApi {

	return &wsApi{
		ctx:    app.Ctx,
		cacher: app.Cacher,
		config: app.Config,
		logger: app.Logger}
}	

func (w *wsApi) SetCache(key, data string, expire int) error {

	const op = "wsapi.cache.SetCache"

	err := w.cacher.Set(w.ctx,
		keyByExternalCache(key),
		data,
		time.Duration(expire)*time.Second)

	if err != nil {
		t := "error setting value to the cache"
		w.logger.Error(t,
			w.logger.Op(op),
			w.logger.Str("key", key),
			w.logger.Err(err))
		return errors.New(t)
	}

	return nil
}

func (w *wsApi) GetCache(key string) (string, bool, error) {

	const op = "wsapi.cache.GetCache"
	var data string

	key = keyByExternalCache(key)
	found, err := w.cacher.Get(w.ctx, key, &data)
	if !found {
		if err != nil {
			t := "error getting value from the cache"
			w.logger.Error(t,
				w.logger.Op(op),
				w.logger.Str("key", key),
				w.logger.Err(err))
			return "", false, errors.New(t)
		}
	}
	return data, found, nil
}

func keyByExternalCache(key string) string {
	return fmt.Sprintf("gate_ws:ws:cache:%s", key)
}
