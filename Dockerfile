FROM --platform=$BUILDPLATFORM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./

# Download dependencies using the checked-in module files.
RUN go mod download

COPY . .

ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -o main .

# Runner small image
FROM alpine:latest

WORKDIR /root/app

COPY --from=builder /app/main .

EXPOSE 53/udp

CMD ["./main"]
