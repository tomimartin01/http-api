FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN go build -o /server ./cmd/...

# # Etapa 2: Production
# FROM alpine:latest AS production
# WORKDIR /app
# RUN apk add --no-cache ca-certificates
# COPY --from=builder /server .
# EXPOSE 8080
# ENTRYPOINT ["/app/server"]


# Etapa 3: Development
FROM alpine:latest AS development
WORKDIR /app
RUN apk add --no-cache ca-certificates
COPY --from=builder /server .
EXPOSE 8080
ENTRYPOINT ["/app/server"]