FROM golang:1.26 AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /methys ./cmd/methys

FROM alpine:3.21
RUN apk add --no-cache \
    curl bash ca-certificates jq gawk sed ripgrep grep \
    kubectl aws-cli
COPY --from=builder /methys /usr/local/bin/methys
EXPOSE 8080
ENV DATABASE_PATH=/data/methys.db
ENTRYPOINT ["methys"]
