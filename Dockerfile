FROM golang:1.27-alpine AS builder
WORKDIR /app

COPY . .
ARG VERSION=dev
RUN  CGO_ENABLED=0 GOOS=linux go build -ldflags "-X main.Version=${VERSION}" -o main main.go

FROM gcr.io/distroless/static@sha256:4c2cd1dee442c9a99924a378c7c126fac8fef14771579ef567c3f2bdd7a5122a AS runtime
WORKDIR /app
COPY --from=builder /app/main /app/main

USER 65532:65532

ENTRYPOINT ["/app/main"]
