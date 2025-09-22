FROM golang:1.23.1 AS builder

WORKDIR /app

COPY . .

ARG TARGETOS
ARG TARGETARCH

RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -o main main.go

FROM alpine:latest

WORKDIR /root/

COPY --from=builder /app/main .

CMD ["./main"]