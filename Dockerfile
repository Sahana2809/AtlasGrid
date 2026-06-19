FROM golang:alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o /bin/scheduler ./cmd/scheduler
RUN CGO_ENABLED=0 go build -o /bin/worker ./cmd/worker
RUN CGO_ENABLED=0 go build -o /bin/benchmark ./cmd/benchmark

FROM alpine:latest
WORKDIR /app
COPY --from=builder /bin/scheduler /app/scheduler
COPY --from=builder /bin/worker /app/worker
COPY --from=builder /bin/benchmark /app/benchmark
