package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"chatserver/app/models"
	"chatserver/nats"
)

func Run(serverURL, natsURL, userName string) error {
	connection, err := nats.ConnectToServer(natsURL)
	if err != nil {
		return err
	}
	defer connection.Close()

	err = nats.SubscribeMessages(connection, printMessage)
	if err != nil {
		return err
	}

	return readInput(os.Stdin, serverURL, userName)
}

func printMessage(message models.Message) {
	fmt.Printf("%s: %s\n", message.User, message.Text)
}

func send(server string, message models.Message) error {
	body, _ := json.Marshal(message)
	response, err := http.Post(server+"/messages", "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	response.Body.Close()

	if response.StatusCode != http.StatusNoContent {
		return fmt.Errorf("send failed: %s", response.Status)
	}
	return nil
}
