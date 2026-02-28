app_name := "time-is-money"

# Run the development server
dev:
    # go run . serve --http=127.0.0.1:8090
    air

# Build the production binary (stripped of debug symbols)
build:
    templ generate
    CGO_ENABLED=0 go build -ldflags="-s -w" -o {{app_name}} .

# Build for all platforms
build-all:
    templ generate
    GOOS=linux   GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/{{app_name}}-linux-amd64 .
    GOOS=darwin  GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/{{app_name}}-darwin-amd64 .
    GOOS=darwin  GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/{{app_name}}-darwin-arm64 .
    GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/{{app_name}}-windows-amd64.exe .

# Run tests
test:
    go test ./...

# Seed the database with test data (scale: 1, 10, 100, 1000)
seed scale="1":
    go run . seed --scale={{scale}}

# Remove build artifacts and data directory
clean:
    rm -f {{app_name}}
    rm -rf bin/ pb_data
