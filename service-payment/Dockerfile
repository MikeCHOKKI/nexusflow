# ─── Payment Service ─────────────────────────────────────────────
FROM golang:1.22-alpine AS builder
WORKDIR /app

# Code partagé, requis par les directives replace de go.mod
COPY protos/gen/go/ ./protos/gen/go/
COPY shared/go/ ./shared/go/

# Dépendances, mises en cache tant que go.mod ne change pas
COPY service-payment/go.mod service-payment/go.sum ./service-payment/
WORKDIR /app/service-payment
RUN go mod download

COPY service-payment/ ./
RUN CGO_ENABLED=0 go build -o /service ./cmd/server

# Tests : docker build --target test (étape ignorée par les builds normaux)
FROM builder AS test
RUN go vet ./... && go test ./...

# Runtime
FROM alpine:3.19
RUN apk --no-cache add ca-certificates tzdata
COPY --from=builder /service /service
EXPOSE 50054
CMD ["/service"]
