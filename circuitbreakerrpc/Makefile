protoc-go-docker:
	docker build . -t circuitbreaker-protobuf-builder
	docker run --rm -u "$(shell id -u):$(shell id -g)" -e HOME=/tmp -v "$(shell pwd):/app" circuitbreaker-protobuf-builder sh -c 'cd /app && make buf-gen'

protoc-go-tools:
	go install github.com/bufbuild/buf/cmd/buf@v1.76.0
	go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.11
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.6.2
	go install github.com/envoyproxy/protoc-gen-validate@v1.3.3
	go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@v2.16.0

buf-gen:
	buf dep update
	buf generate
