# Start from golang base image
FROM golang:1.26.1-alpine3.23 AS builder

EXPOSE 8080

WORKDIR /app

COPY . .

RUN go mod download

RUN go build -o ./bin/backend ./cmd/main.go


# RUN State
FROM alpine:3.23.3
WORKDIR /app
COPY --from=builder /app/bin/backend /usr/local/bin/backend
COPY configs ./configs
COPY db/migration ./db/migration
COPY scripts ./scripts

RUN apk add --no-cache tzdata
ENV TZ="UTC"


CMD ["/usr/local/bin/backend"]