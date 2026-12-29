FROM golang:1.27-alpine AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .
RUN go build -v -o server cmd/server/main.go

EXPOSE 8080

FROM scratch

COPY --from=builder /app/server /server

USER 10001:10001

ENTRYPOINT ["./server"]