FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build a static binary; use build platform args when available for multi-arch builds.
ARG TARGETOS=linux
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=${TARGETARCH:-$(go env GOARCH)} \
  go build -trimpath -ldflags="-s -w" -o /bin/go-keycloak-demo ./cmd/api

FROM alpine:3.21

RUN addgroup -S app && adduser -S -G app -H -D appuser

WORKDIR /app
COPY --from=builder /bin/go-keycloak-demo /app/go-keycloak-demo

USER appuser
ENV APP_PORT=8080
EXPOSE 8080

CMD ["/app/go-keycloak-demo"]
