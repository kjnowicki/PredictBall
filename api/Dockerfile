FROM golang:1.26-alpine AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/predictball-api main.go

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app
COPY --from=builder /out/predictball-api /app/predictball-api

EXPOSE 8080 8081
ENTRYPOINT ["/app/predictball-api"]
