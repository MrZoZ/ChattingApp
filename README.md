# ChatApp

A simple group chat written in Go. Clients send messages to the server over plain HTTP, the server publishes them to NATS, and clients receive them by subscribing to NATS.

## Run with Docker

Run these from the project root.

1. Stop anything left over from an earlier run:
   ```
   docker compose down
   ```
2. Start NATS and wait until it is healthy:
   ```
   docker compose up -d --wait nats
   ```
3. Build the app image and start the server:
   ```
   docker compose up -d --build --wait server
   ```
   This builds the `chatapp` image, which holds both the server and the client, so run it again after any Go code change.
4. Check that both are healthy:
   ```
   docker compose ps
   ```
5. Start a client in one terminal:
   ```
   docker compose run --rm client alice
   ```
6. Start a second client in another terminal:
   ```
   docker compose run --rm client bob
   ```
7. Type a message and press Enter. It shows up in both terminals. Type `/quit` to leave.
8. Stop everything:
   ```
   docker compose down
   ```

Steps 2 and 3 can also be done in one go with `docker compose up -d --build`. The client is not started by `up`, because each client runs in its own terminal with its own name.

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
