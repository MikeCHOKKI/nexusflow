module github.com/MikeCHOKKI/nexusflow/api-gateway

go 1.22

require (
	github.com/gorilla/mux v1.8.1
	github.com/redis/go-redis/v9 v9.5.1
	google.golang.org/grpc v1.64.0
)

require google.golang.org/protobuf v1.33.0 // indirect

require (
	github.com/MikeCHOKKI/nexusflow/protos/gen/go v0.0.0-00010101000000-000000000000
	github.com/MikeCHOKKI/nexusflow/shared/go v0.0.0-00010101000000-000000000000
	github.com/cespare/xxhash/v2 v2.2.0 // indirect
	github.com/dgryski/go-rendezvous v0.0.0-20200823014737-9f7001d12a5f // indirect
	golang.org/x/net v0.22.0 // indirect
	golang.org/x/sys v0.18.0 // indirect
	golang.org/x/text v0.14.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20240318140521-94a12d6c2237 // indirect
)

replace github.com/MikeCHOKKI/nexusflow/protos/gen/go => ../protos/gen/go

replace github.com/MikeCHOKKI/nexusflow/shared/go => ../shared/go
