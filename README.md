# etcd-metrics-proxy

Run this proxy alongside etcd to let Prometheus scrape metrics without
holding the etcd client key. Restrict access to the HTTP listener to trusted
scrapers. It binds to all interfaces and requires no authentication.

## Run

Build with Go 1.26.12 or newer. For a local etcd instance, run

```sh
go build .
./etcd-metrics-proxy \
  -etcd-ca /etc/etcd/ca.pem \
  -etcd-cert /etc/etcd/client.pem \
  -etcd-key /etc/etcd/client-key.pem
```

Point Prometheus at port 2381 and path `/metrics`. The proxy uses mutual TLS
to reach `https://localhost:2379/metrics`. Other paths return `ok` locally,
so a probe of `/` only checks that the proxy is running.

| Option | Default | Purpose |
| --- | --- | --- |
| `-port` | 2381 | Listen for HTTP scrapes |
| `-upstream-host` | localhost | Connect to this etcd hostname or IP address |
| `-upstream-port` | 2379 | Connect to this etcd HTTPS port |
| `-upstream-server-name` | localhost | Verify this name against the etcd server certificate |

All three PEM files in the example are required. The proxy exits if it
cannot read or parse them at startup. It checks their contents every second
and keeps the previous TLS settings if a file becomes unreadable or invalid
or the key no longer matches the client certificate.

Run `make check test` for static checks and tests. Use `make image/build` to
build a local container image.

## License

The proxy is released under the [MIT License](LICENSE).
