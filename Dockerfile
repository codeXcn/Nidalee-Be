# Stage 1: Build the application
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download all dependencies. Dependencies will be cached if the go.mod and go.sum files are not changed
RUN go mod download

# Copy the source code into the container
COPY . .

# Build the Go app
# -o my-gin-app: specifies the output file name
# -v: prints the names of packages as they are compiled
# -ldflags "-s -w": strips debugging information, reducing the binary size
RUN CGO_ENABLED=0 GOOS=linux go build -v -o my-gin-app ./cmd/server

# Stage 2: Create the final, lightweight image
FROM alpine:latest

WORKDIR /root/

# Copy the pre-built binary from the builder stage
COPY --from=builder /app/my-gin-app .

# Copy config files
COPY --from=builder /app/configs ./configs/

# Expose port 8080 to the outside world
EXPOSE 8080

# Command to run the executable
CMD ["./my-gin-app"]
