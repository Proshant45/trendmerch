FROM golang:1.26.10-alpine AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download
RUN GOBIN=/usr/local/bin GOFLAGS="-tags=no_clickhouse,no_libsql,no_mssql,no_mysql,no_sqlite3,no_vertica,no_ydb" \
    go install github.com/pressly/goose/v3/cmd/goose@v3.27.1

COPY . .

RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o main ./cmd/api \
    && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bootstrap-admin ./cmd/bootstrap-admin

FROM alpine:3.20.1 AS prod
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app \
    && adduser -S -G app app
COPY --from=build /app/main /app/main
COPY --from=build /app/bootstrap-admin /app/bootstrap-admin
COPY --from=build /usr/local/bin/goose /usr/local/bin/goose
COPY --from=build /app/db/migrations /app/db/migrations
COPY scripts/migrate.sh /app/bin/migrate
RUN chmod 755 /app/bin/migrate
USER app
EXPOSE 8080
CMD ["./main"]
