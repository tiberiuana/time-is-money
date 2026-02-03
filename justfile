app_name := "time-is-money"

# Run the development server
dev:
    go run . serve

# Build the production binary
build:
    CGO_ENABLED=0 go build -o {{app_name}} .

# Remove build artifacts and data directory
clean:
    rm -f {{app_name}}
    rm -rf pb_data
