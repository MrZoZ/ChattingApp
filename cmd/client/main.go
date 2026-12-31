package main

import (
	"cmp"
	"log"
	"os"

	"chatserver/app/client"
)

func main() {
	if len(os.Args) != 2 || os.Args[1] == "" {
		log.Fatal("usage: Add name or btrunish el app")
	}
	serverURL := cmp.Or(os.Getenv("SERVER_URL"), "http://localhost:9000")
	natsURL := cmp.Or(os.Getenv("NATS_URL"), "nats://localhost:4222")

	if err := client.Run(serverURL, natsURL, os.Args[1]); err != nil {
		log.Fatal(err)
	}
}
