# ─── API Gateway ─────────────────────────────────────────────
FROM golang:1.22-alpine AS builder
WORKDIR /app

# Code partagé, requis par les directives replace de go.mod
COPY protos/gen/go/ ./protos/gen/go/
COPY shared/go/ ./shared/go/

# Dépendances, mises en cache tant que go.mod ne change pas
COPY api-gateway/go.mod api-gateway/go.sum ./api-gateway/
WORKDIR /app/api-gateway
RUN go mod download

COPY api-gateway/ ./
RUN CGO_ENABLED=0 go build -o /gateway ./cmd/server

# Tests : docker build --target test (étape ignorée par les builds normaux)
FROM builder AS test
RUN go vet ./... && go test ./... && cd ../shared/go && go vet ./... && go test ./...

# Runtime
FROM alpine:3.19
RUN apk --no-cache add ca-certificates tzdata
COPY --from=builder /gateway /gateway
EXPOSE 8080
CMD ["/gateway"]
