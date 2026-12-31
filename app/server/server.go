package server

import (
	"fmt"
	"log"
	"net/http"

	"chatserver/app/models"
	"chatserver/nats"
)

func Run(addr, natsURL string) error {
	connection, err := nats.ConnectToServer(natsURL) // slema + connected  -> publish / subscribe / close
	if err != nil {
		return fmt.Errorf("cannot connect to NATS: %w", err)
	}
	defer connection.Close() // defer function

	//Layer system
	service := &models.Service{Nats: connection} // -> Resources + logic + actual code
	controller := &Controller{Service: service}  // handle HTTP + Status code

	log.Printf("chat server listening on %s", addr)
	return http.ListenAndServe(addr, Routes(controller))
}
