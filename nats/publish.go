package nats

import (
	"encoding/json"

	"chatserver/app/models"

	"github.com/nats-io/nats.go"
)

func PublishMessage(connection *nats.Conn, message models.Message) error {
	data, err := json.Marshal(message) // opaque bytes
	if err != nil {
		return err
	}
	return connection.Publish(messagesSubject, data)
}
