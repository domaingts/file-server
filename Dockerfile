FROM golang:1.27.5-alpine3.25 AS builder

WORKDIR /app

COPY . .

RUN CGO_ENABLED=0 go build -o file-server ./cmd/server/


FROM alpine:3.25 AS dist

WORKDIR /app

ENV DB_PATH=/app/db/sqlite.db

COPY --from=builder /app/file-server .

ENTRYPOINT [ "./file-server" ]
