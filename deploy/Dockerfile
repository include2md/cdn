FROM golang:1.25-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/asset-server ./cmd/asset-server

FROM alpine:3.22
RUN adduser -D -u 10001 app && apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /out/asset-server /app/asset-server
USER app
EXPOSE 8080
ENTRYPOINT ["/app/asset-server"]
