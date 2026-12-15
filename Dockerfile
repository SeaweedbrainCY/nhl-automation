FROM golang:1.27-alpine AS builder
WORKDIR /app

COPY . .

RUN  CGO_ENABLED=0 GOOS=linux go build -ldflags "-X main.Version=${VERSION}" -o main main.go

FROM gcr.io/distroless/static AS runtime
WORKDIR /app
COPY --from=builder /app/main /app/main

USER 65532:65532

ENTRYPOINT ["/app/main"]
