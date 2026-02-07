package models

type Gate interface {
	SendMessage(msg Msg) error
}

type WS interface {
	AuthToken(device *Device) (*AuthToken, error)
	Connection(id string, conn Conn) error
}

type WSApi interface {
	SetCache(key, value string, expire int) error
	GetCache(key string) (string, bool, error)
}
type Services interface {
	Gate
	WS
	WSApi
}