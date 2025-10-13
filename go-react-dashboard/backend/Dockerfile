FROM golang:1.21-alpine AS build

WORKDIR /src

# Copy go.mod and go.sum first to leverage Docker cache
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the binary
RUN go build -o api .

# Stage 2: Minimal runtime image
FROM alpine:3.18

WORKDIR /app

# Copy the binary from the build stage
COPY --from=build /src/api /app/api

# Expose the backend port
EXPOSE 8080

# Run the binary
CMD ["./api"]
