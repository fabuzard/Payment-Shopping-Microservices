FROM golang:1.24-alpine AS build

WORKDIR /app
COPY . .

RUN go mod download
RUN go build -o payment-service main.go

FROM alpine:latest
WORKDIR /app
COPY --from=build /app/payment-service /app/payment-service
COPY .env .env

EXPOSE 8081 50051
CMD ["./payment-service"]