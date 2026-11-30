FROM golang:1.26.0-bookworm AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /app/cmd/table_flow/exe /app/cmd/table_flow

FROM alpine:3.23
WORKDIR /app
COPY --from=builder /app/cmd/table_flow/exe /app
ENV PROJECT_ROOT=/app
CMD ["/app/exe"]