FROM golang:1.22
WORKDIR /app
COPY . .
RUN go build -o notes-api .
EXPOSE 8080
CMD ["./notes-api"]
