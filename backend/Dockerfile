FROM golang:alpine

WORKDIR /app

COPY go.mod ./
COPY *.go ./

RUN go build -o server .

EXPOSE 8080

CMD ["./server"]