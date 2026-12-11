# Build tahap 1: kompilasi server Go
FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/server ./cmd/server

# Tahap 2: image kecil untuk dijalankan
FROM alpine:3.20
RUN apk add --no-cache ca-certificates && adduser -D -u 10001 app
WORKDIR /app
COPY --from=build /out/server ./server
COPY templates ./templates
COPY static ./static
COPY migrations ./migrations
USER app
ENV APP_ENV=production
EXPOSE 10000
CMD ["./server"]
