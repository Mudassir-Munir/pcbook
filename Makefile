PROTOC = protoc
PROTO_DIR = proto
OUT_DIR = pb

PROTO_FILES := $(wildcard $(PROTO_DIR)/*.proto)

gen:
	@echo "Generating Go code from .proto files..."
	$(PROTOC) \
		--proto_path=$(PROTO_DIR) \
		--go_out=$(OUT_DIR) --go_opt=paths=source_relative \
		--go-grpc_out=$(OUT_DIR) --go-grpc_opt=paths=source_relative \
		$(PROTO_FILES)
	@echo "✅ Generation complete!"
	
test:
	go test -cover -race ./...	

server:
	go run cmd/server/main.go -port 8080

client:
	go run cmd/client/main.go -address 0.0.0.0:8080	
