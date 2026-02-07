package models

import (
	"context"
	"time"
)

type Hub interface {
	Run()
	Register(act ActiveDevice)
	UnRegister(act ActiveDevice)
	Broadcast(msg Msg)
	Count() int
}

type ActiveDevice interface {
	ReadMessage(ctx context.Context, readTimeout time.Duration) error
	WriteMessage(ctx context.Context) error
	SendMessage(msg Msg) error
	Close() error

	GetId() string
	GetCity() City
	GetBranche() Branche
	GetEmployee() Employee

	GetDataFilterByDevice(act ActiveDevice) FilterDevices
}

type FilterDevices interface {
	GetId() string
	GetDataFilterByDevice(act ActiveDevice) FilterDevices
}

type Device struct {
	Date     time.Time `json:"date"`
	Id       string    `json:"id" binding:"required"`
	City     City      `json:"city" binding:"required"`
	Branche  Branche   `json:"branche" binding:"required"`
	Employee Employee  `json:"employee" binding:"required"`
}
