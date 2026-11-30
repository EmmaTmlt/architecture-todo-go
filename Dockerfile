FROM golang:1.27-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go test ./...

RUN CGO_ENABLED=0 go build -o /todo ./cmd

FROM scratch

COPY --from=builder /todo /todo

ENTRYPOINT ["/todo"]
