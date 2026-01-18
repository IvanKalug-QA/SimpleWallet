FROM golang:1.24

WORKDIR /app

COPY . .

RUN go mod download

WORKDIR /app/cmd

RUN GOOS=linux go build -o app

EXPOSE 8080

CMD [ "./app" ]