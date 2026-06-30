FROM golang:1.26 AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /methys ./cmd/methys

FROM alpine:3.21
RUN apk add --no-cache \
    curl bash ca-certificates \
    kubectl aws-cli docker-cli \
    # terraform not in Alpine repos — install via HashiCorp if needed
    && wget -q https://releases.hashicorp.com/terraform/1.10.3/terraform_1.10.3_linux_amd64.zip \
    && unzip -q terraform_1.10.3_linux_amd64.zip -d /usr/local/bin \
    && rm terraform_1.10.3_linux_amd64.zip \
    && chmod +x /usr/local/bin/terraform
COPY --from=builder /methys /usr/local/bin/methys
EXPOSE 8080
ENV DATABASE_PATH=/data/methys.db
ENTRYPOINT ["methys"]
