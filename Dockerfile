FROM golang:1.26.12 AS builder
WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY *.go ./
RUN CGO_ENABLED=0 go build \
    -mod=readonly \
    -trimpath \
    -o /etcd-metrics-proxy .

FROM scratch

COPY --from=builder /etcd-metrics-proxy /

ENTRYPOINT ["/etcd-metrics-proxy"]
EXPOSE 2381
