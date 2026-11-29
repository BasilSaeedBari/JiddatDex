FROM golang:1.26-alpine AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/jiddatdex .

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app

COPY --from=builder /out/jiddatdex /app/jiddatdex
RUN mkdir -p /app/data

ENV PORT=8090
ENV DB_PATH=/app/data/jiddatdex.db
EXPOSE 8090

ENTRYPOINT ["/app/jiddatdex"]
