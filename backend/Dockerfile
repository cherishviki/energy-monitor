 FROM golang:1.22-alpine AS builder
 WORKDIR /app
 COPY . .
 RUN CGO_ENABLED=0 GOOS=linux GOPROXY=off go build -mod=vendor -o /server ./cmd/server
 
 FROM alpine:3.19
 RUN apk --no-cache add ca-certificates tzdata
 WORKDIR /app
 COPY --from=builder /server .
 COPY config/config.yaml.example ./config/config.yaml
 EXPOSE 8080
 CMD ["./server"]
