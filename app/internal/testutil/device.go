package testutil

import (
	"context"
	"gate_ws/app/internal/models"
	"time"
)

type TestActiveDevice struct {
	Id       string
	City     models.City
	Branche  models.Branche
	Employee models.Employee
}

func (t *TestActiveDevice) ReadMessage(ctx context.Context, readTimeout time.Duration) error { return nil }
func (t *TestActiveDevice) WriteMessage(ctx context.Context) error                           { return nil }
func (t *TestActiveDevice) SendMessage(msg models.Msg) error                                 { return nil }
func (t *TestActiveDevice) Close() error                                                     { return nil }
func (t *TestActiveDevice) GetId() string                                                    { return t.Id }
func (t *TestActiveDevice) GetCity() models.City                                             { return t.City }
func (t *TestActiveDevice) GetBranche() models.Branche                                       { return t.Branche }
func (t *TestActiveDevice) GetEmployee() models.Employee                                     { return t.Employee }
func (t *TestActiveDevice) GetDataFilterByDevice(act models.ActiveDevice) models.FilterDevices { return act.GetDataFilterByDevice(act) }