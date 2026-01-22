BINARY_NAME=xSOCD.engine

build:
	go build -o bin/$(BINARY_NAME) main.go

run:
	go run main.go

clean:
	rm -rf bin/ storage/ system.db

ping:
	@echo "📡 Pinging xSOCD.engine..."
	@curl -s http://localhost:8080/api/v1/version | jq .