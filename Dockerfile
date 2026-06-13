FROM golang:1.26-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG VERSION
ARG COMMIT
ARG PUBLISHER_NAME=rkriad585
ARG PUBLISHER_EMAIL=rkriad585@gmail.com

RUN CGO_ENABLED=0 go build -trimpath \
    -ldflags "-s -w \
    -X 'main.Version=${VERSION}' \
    -X 'main.Commit=${COMMIT}' \
    -X 'main.PublisherName=${PUBLISHER_NAME}' \
    -X 'main.PublisherEmail=${PUBLISHER_EMAIL}'" \
    -o /usr/local/bin/neoassist ./cmd/neoassist

FROM scratch

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/local/bin/neoassist /neoassist

ENV NEOASSIST_HOME=/data

ENTRYPOINT ["/neoassist"]
CMD ["--help"]
