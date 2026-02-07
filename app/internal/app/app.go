package app

import (
	"context"
	"gate_ws/app/internal/config"
	"gate_ws/app/internal/lib/caching"
	"gate_ws/app/internal/lib/logging"
	"gate_ws/app/internal/storage/repository"
)

type App struct {
	Ctx    context.Context
	Store  repository.Repositorer
	Cacher caching.Cacher
	Config *config.Config
	Logger logging.Logger
	Cancel context.CancelFunc
}

func New(ctx context.Context, store repository.Repositorer, caсher caching.Cacher, c *config.Config, logger logging.Logger, cancel context.CancelFunc) App {
	return App{
		Ctx:    ctx,
		Store:  store,
		Cacher: caсher,
		Config: c,
		Logger: logger,
		Cancel: cancel}
}
