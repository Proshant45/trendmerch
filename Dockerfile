FROM golang:1.26.4-alpine AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download
RUN GOBIN=/usr/local/bin GOFLAGS="-tags=no_clickhouse,no_libsql,no_mssql,no_mysql,no_sqlite3,no_vertica,no_ydb" \
    go install github.com/pressly/goose/v3/cmd/goose@v3.27.1

COPY . .

RUN go build -o main cmd/api/main.go

FROM alpine:3.20.1 AS prod
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app \
    && adduser -S -G app app
COPY --from=build /app/main /app/main
COPY --from=build /usr/local/bin/goose /usr/local/bin/goose
COPY --from=build /app/db/migrations /app/db/migrations
USER app
EXPOSE 8080
CMD ["./main"]
