FROM nats:2-alpine
HEALTHCHECK --interval=2s --retries=10 CMD wget -qO- http://127.0.0.1:8222/healthz
