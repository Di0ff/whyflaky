FROM golang:1.21-alpine AS builder

RUN apk add --no-cache git

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o whyflaky ./cmd/agent

FROM alpine:latest

RUN apk add --no-cache \
    git \
    bash \
    jq \
    bc \
    curl \
    ca-certificates \
    github-cli

COPY --from=builder /build/whyflaky /usr/local/bin/whyflaky

COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

WORKDIR /github/workspace

ENTRYPOINT ["/entrypoint.sh"]
