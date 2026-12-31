package client

import (
	"bufio"
	"io"

	"chatserver/app/models"
)

func readInput(in io.Reader, server, user string) error {
	scanner := bufio.NewScanner(in)
	for scanner.Scan() {
		text := scanner.Text()
		if text == "/quit" {
			break
		}
		if text == "" {
			continue
		}
		if err := send(server, models.Message{User: user, Text: text}); err != nil {
			return err
		}
	}
	return scanner.Err()
}
