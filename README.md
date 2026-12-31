# ChatApp

A simple group chat written in Go. Clients send messages to the server over plain HTTP, the server publishes them to NATS, and clients receive them by subscribing to NATS.

## Run with Docker

Run these from the project root.

1. Start NATS and the server:
   ```
   docker compose up -d --build
   ```
2. Check that both are healthy:
   ```
   docker compose ps
   ```
3. Start a client in one terminal:
   ```
   docker compose run --rm client alice
   ```
4. Start a second client in another terminal:
   ```
   docker compose run --rm client bob
   ```
5. Type a message and press Enter. It shows up in both terminals. Type `/quit` to leave.
6. Stop everything:
   ```
   docker compose down
   ```

To start the pieces one at a time, run `docker compose up -d nats`, then `docker compose up -d server`, then the client command. See [docker/README.md](docker/README.md) for details.

## Run without Docker

Needs Go 1.26 or newer and a NATS server. To start only NATS:

```
docker compose up -d nats
```

## Run the server

```
go run ./cmd/server
```

It listens on port `9000`. Press Ctrl+C to stop it. The server stores no messages; it only publishes them to NATS.

## Run the client

```
go run ./cmd/client alice
```

Type a message and press Enter. Type `/quit` to leave.

## API

| Request | Meaning | Success | Errors |
|---|---|---|---|
| `POST /messages` with `{"user":"alice","text":"hello"}` | alice sends a message | `204` | `400` bad or too large body |

Clients receive messages straight from NATS, so there is no polling.

## How it fits together

```
client  --HTTP POST-->  server  --publish-->  NATS
client  <--------------subscribe--------------  NATS
```

Both the server and the client read `NATS_URL` (default `nats://localhost:4222`). The client also reads `SERVER_URL` (default `http://localhost:9000`).

## Project layout

```
cmd/server/        starts the server
cmd/client/        command-line client
nats/              connects, publishes and subscribes to NATS
docker/            App/Dockerfile and Nats/Dockerfile
app/
  models/            data structs (Message, Service)
  server/            the server package, one file per job:
    server.go          Run(addr) starts the HTTP server
    controller.go      HTTP routes and handlers
  client/            client code: HTTP send, NATS subscribe and terminal input/output
```

## Build

```
go build ./cmd/server
go build ./cmd/client
go vet ./app/... ./nats
```

## Status

- Server: done.
- Client: done.
