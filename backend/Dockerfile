FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod ./
# COPY go.sum ./
RUN go mod download
COPY . .
RUN go build -o main .

FROM alpine:latest
RUN apk add --no-cache nmap nmap-scripts scapy tcpdump python3 py3-pip py3-requests
# Create non-root user
RUN adduser -D -u 1000 nonroot
USER nonroot
WORKDIR /home/nonroot
COPY --from=builder /app/main .
EXPOSE 8080
CMD ["./main"]
