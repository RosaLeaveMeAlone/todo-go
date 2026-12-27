# syntax=docker/dockerfile:1

FROM golang:1.27-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# CGO_ENABLED=0 drops the libc dependency, which is what lets the next stage be
# an image with no operating system in it.
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /bin/api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /bin/api /api

USER nonroot:nonroot

EXPOSE 8080

ENTRYPOINT ["/api"]
