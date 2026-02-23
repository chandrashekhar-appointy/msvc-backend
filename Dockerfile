FROM golang:1.22-alpine AS builder
WORKDIR /src
COPY go.mod .
COPY cmd ./cmd
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/backend ./cmd/server

FROM alpine:3.20
WORKDIR /app
COPY --from=builder /out/backend /usr/local/bin/backend
EXPOSE 8080
CMD ["/usr/local/bin/backend"]
