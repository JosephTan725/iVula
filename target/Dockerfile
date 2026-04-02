FROM golang:1.24-alpine
WORKDIR /app
COPY . .
RUN go build -o target .
# Vulnerable app should run as non-root too, but for exploit demo we keep it simple
RUN adduser -D -u 1000 vulnuser
USER vulnuser
EXPOSE 8081
CMD ["./target"]
