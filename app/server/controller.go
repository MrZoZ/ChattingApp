package server

import (
	"encoding/json"
	"errors"
	"net/http"

	"chatserver/app/models"
	"chatserver/nats"
)

const maxBodyBytes = 4096

type Controller struct {
	Service *models.Service
}

func Routes(controller *Controller) http.Handler {
	MuxRouter := http.NewServeMux() // -> router

	MuxRouter.HandleFunc("POST /messages", controller.PostMessage)
	return MuxRouter
}

func (controller *Controller) PostMessage(w http.ResponseWriter, r *http.Request) {
	message, err := readMessage(w, r)
	if err != nil {
		http.Error(w, "invalid message", http.StatusBadRequest)
		return
	}

	if err := nats.PublishMessage(controller.Service.Nats, message); err != nil {
		http.Error(w, "could not send message", http.StatusBadGateway)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func readMessage(w http.ResponseWriter, r *http.Request) (models.Message, error) {
	var message models.Message
	body := http.MaxBytesReader(w, r.Body, maxBodyBytes)
	if err := json.NewDecoder(body).Decode(&message); err != nil {
		return message, err
	}
	if message.User == "" || message.Text == "" {
		return message, errors.New("empty user or text")
	}
	return message, nil
}
