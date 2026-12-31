package nats

import (
	"encoding/json"

	"chatserver/app/models"

	"github.com/nats-io/nats.go"
)

func decodeMessage(data []byte) (models.Message, error) {
	var message models.Message
	err := json.Unmarshal(data, &message)
	return message, err
}

func onMessage(received *nats.Msg, handle func(models.Message)) {
	message, err := decodeMessage(received.Data)
	if err != nil {
		return
	}
	handle(message)
}

func SubscribeMessages(connection *nats.Conn, handle func(models.Message)) error {
	_, err := connection.Subscribe(messagesSubject, func(received *nats.Msg) { // the raw JSON bytes
		onMessage(received, handle)
	})
	return err
}
