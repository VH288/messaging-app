FROM golang:1.25.1-alpine

WORKDIR /app

COPY go.mod go.sum ./

COPY vendor ./vendor

COPY . .

RUN go build -mod=vendor -o messaging-app

RUN chmod +x messaging-app

EXPOSE 4000

EXPOSE 8080

CMD ["./messaging-app"]
