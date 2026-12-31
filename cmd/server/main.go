package main

import (
	"cmp"
	"log"
	"os"

	"chatserver/app/server"
)

const addr = ":9000"

func main() {
	natsURL := cmp.Or(os.Getenv("NATS_URL"), "nats://localhost:4222")

	log.Fatal(server.Run(addr, natsURL))
}
