package models

import "github.com/nats-io/nats.go"

type Service struct {
	Nats *nats.Conn
}
