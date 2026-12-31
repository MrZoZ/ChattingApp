package nats

import "github.com/nats-io/nats.go"

const messagesSubject = "chat.messages" // channel name bt3t nats (publishers and subscribers) bytf2o

func ConnectToServer(url string) (*nats.Conn, error) {
	return nats.Connect(url, nats.MaxReconnects(-1))
}
