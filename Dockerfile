FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY . .

RUN CGO_ENABLED=0 go build -ldflags='-w -s' -o dijkstra cmd/server/main.go

FROM scratch

COPY --from=builder /app/dijkstra /dijkstra

COPY --from=builder /app/statics /statics

EXPOSE 8080

ENTRYPOINT ["/dijkstra"]
