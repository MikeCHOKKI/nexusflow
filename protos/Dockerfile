# Régénère le code Go partagé avec des versions figées : make proto
FROM golang:1.25-alpine AS gen
RUN apk --no-cache add curl unzip
RUN curl -fsSL -o /tmp/protoc.zip https://github.com/protocolbuffers/protobuf/releases/download/v25.1/protoc-25.1-linux-x86_64.zip && \
    unzip -q /tmp/protoc.zip -d /usr/local
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.11 && \
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.6.2
WORKDIR /protos
COPY protos/*.proto ./
RUN mkdir /out && protoc -I . \
        --go_out=/out --go_opt=paths=source_relative \
        --go-grpc_out=/out --go-grpc_opt=paths=source_relative *.proto

FROM scratch
COPY --from=gen /out/ /
