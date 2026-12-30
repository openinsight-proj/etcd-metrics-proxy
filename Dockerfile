FROM golang:1.26.12 AS compile
WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -o /out/etcd-metrics-proxy .

FROM scratch
COPY --from=compile /out/ /
EXPOSE 2381
ENTRYPOINT ["/etcd-metrics-proxy"]
