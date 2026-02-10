app_name := "time-is-money"

# Run the development server
dev:
    # go run . serve --http=127.0.0.1:8090
    air 

# Build the production binary
build:
    templ generate
    CGO_ENABLED=0 go build -o {{app_name}} .

# Seed the database with test data (scale: 1, 10, 100, 1000)
seed scale="1":
    go run . seed --scale={{scale}}

# Remove build artifacts and data directory
clean:
    rm -f {{app_name}}
    rm -rf pb_data
