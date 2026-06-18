FROM golang:alpine

WORKDIR /app

COPY go.mod ./
COPY main.go ./

RUN go build -o server main.go

EXPOSE 8080

CMD ["./server"]