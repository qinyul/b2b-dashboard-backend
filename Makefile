.PHONY: test test-api run build clean

# ---------------------------------------------------------
# Environment Variables for Colima & Apple Silicon
# ---------------------------------------------------------
export DOCKER_HOST=unix://$(HOME)/.colima/default/docker.sock
export TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE=/var/run/docker.sock
export CGO_ENABLED=0

# ---------------------------------------------------------
# Commands
# ---------------------------------------------------------

# Run all tests in the project
test:
	go test -v ./...

# Run only the API integration tests
test-api:
	go test -v ./api/...

# Run the local server
run:
	go run main.go

# Build the binary (useful to verify compilability)
build:
	go build -o bin/server main.go

clean:
	rm -rf bin/