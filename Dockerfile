# BUILD STAGE
FROM golang AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build main.go in root
RUN CGO_ENABLED=0 GOOS=linux go build -o server main.go

# RUN STAGE
FROM alpine:latest

WORKDIR /app
COPY --from=builder /app/server .

EXPOSE 8080

CMD ["./server"]
