FROM golang:1.24-alpine AS builder
WORKDIR /src
RUN apk add --no-cache git ca-certificates
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
ARG BUILD_DATE=unknown
ARG AUTHOR="Ethical Hacker India — https://github.com/Ethical-Hacker-India"
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath \
    -ldflags="-s -w -X main.Version=${VERSION} -X main.BuildDate=${BUILD_DATE} -X 'main.Author=${AUTHOR}'" \
    -o /bin/403bypass .

FROM alpine:3.21
RUN apk add --no-cache ca-certificates curl
WORKDIR /403bypass
COPY --from=builder /bin/403bypass /usr/local/bin/403bypass
COPY payloads/ /403bypass/payloads/
EXPOSE 8080
ENTRYPOINT ["403bypass"]