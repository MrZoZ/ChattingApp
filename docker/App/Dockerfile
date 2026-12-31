FROM golang:1.26-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/server ./cmd/server && CGO_ENABLED=0 go build -o /out/client ./cmd/client

FROM alpine:3
COPY --from=build /out/ /usr/local/bin/
USER nobody
EXPOSE 9000
CMD ["server"]
