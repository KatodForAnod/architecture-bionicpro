FROM golang:latest

# Build app
WORKDIR /app
COPY . .
RUN go mod download
RUN go mod tidy

RUN go build -o app

EXPOSE 8000

CMD ["./app"]