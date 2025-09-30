# dockerfile
FROM golang:1.24.2 AS builder
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /ingestor ./cmd/ingestor

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /ingestor /ingestor
ENTRYPOINT ["/ingestor"]