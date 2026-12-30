module github.com/MikeCHOKKI/nexusflow/api-gateway

go 1.27.0

require (
	github.com/MikeCHOKKI/nexusflow/protos/gen/go v0.0.0-00010101000000-000000000000
	github.com/MikeCHOKKI/nexusflow/shared/go v0.0.0-00010101000000-000000000000
	github.com/gorilla/mux v1.8.1
	github.com/redis/go-redis/v9 v9.24.1
	google.golang.org/grpc v1.86.0
)

require (
	github.com/beorn7/perks v1.0.1 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/munnerz/goautoneg v0.0.0-20191010083416-a7dc8b61c822 // indirect
	github.com/pandatix/go-abnf v0.6.0 // indirect
	github.com/prometheus/client_golang v1.25.0 // indirect
	github.com/prometheus/client_model v0.6.3 // indirect
	github.com/prometheus/common v0.75.0 // indirect
	github.com/prometheus/procfs v0.23.0 // indirect
	go.uber.org/atomic v1.12.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261221170044-6871568f69e5 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)

replace github.com/MikeCHOKKI/nexusflow/protos/gen/go => ../protos/gen/go

replace github.com/MikeCHOKKI/nexusflow/shared/go => ../shared/go
