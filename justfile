app_name := "time-is-money"

# Run the development server
dev:
    # go run . serve --http=127.0.0.1:8090
    air 

# Build the production binary
build:
    templ generate
    CGO_ENABLED=0 go build -o {{app_name}} .

# Remove build artifacts and data directory
clean:
    rm -f {{app_name}}
    rm -rf pb_data
