FROM golang:1.21-alpine AS builder

WORKDIR /app
RUN apk add --no-cache git ca-certificates

COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o chainescrow-nexus ./cmd/server

FROM alpine:3.19

WORKDIR /app
RUN apk --no-cache add ca-certificates
COPY --from=builder /app/chainescrow-nexus ./chainescrow-nexus
COPY --from=builder /app/api/docs ./api/docs

EXPOSE 8080
CMD ["./chainescrow-nexus"]
