package main

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strconv"
	"sync/atomic"
	"time"
)

type credentials struct {
	ca, cert, key string
}

func (files credentials) read() (credentials, error) {
	var data credentials
	for _, part := range []struct {
		path string
		dest *string
	}{
		{files.ca, &data.ca}, {files.cert, &data.cert}, {files.key, &data.key},
	} {
		b, err := os.ReadFile(part.path)
		if err != nil {
			return credentials{}, err
		}
		*part.dest = string(b)
	}
	return data, nil
}

type scraper struct {
	target url.URL
	name   string
	files  credentials
	loaded credentials // Only the reload loop accesses this snapshot.
	active atomic.Pointer[httputil.ReverseProxy]
}

func (s *scraper) reload() error {
	data, err := s.files.read()
	if err != nil {
		return err
	}
	if s.active.Load() != nil && data == s.loaded {
		return nil
	}

	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM([]byte(data.ca)) {
		return errors.New("no CA certificates found")
	}
	pair, err := tls.X509KeyPair([]byte(data.cert), []byte(data.key))
	if err != nil {
		return err
	}
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			ServerName: s.name, RootCAs: roots, Certificates: []tls.Certificate{pair},
			MinVersion: tls.VersionTLS12,
		},
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		IdleConnTimeout:       90 * time.Second,
	}
	next := &httputil.ReverseProxy{
		Transport: transport,
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(&s.target)
			r.Out.URL.Path = "/metrics"
			r.Out.URL.RawPath = ""
		},
	}
	old := s.active.Swap(next)
	s.loaded = data
	if old != nil {
		old.Transport.(*http.Transport).CloseIdleConnections()
	}
	return nil
}

func (s *scraper) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/metrics" {
		if _, err := fmt.Fprint(w, "ok"); err != nil {
			log.Printf("writing health response: %v", err)
		}
		return
	}
	s.active.Load().ServeHTTP(w, r)
}

func main() {
	listen := flag.Int("port", 2381, "HTTP scrape port")
	host := flag.String("upstream-host", "localhost", "etcd address")
	port := flag.Int("upstream-port", 2379, "etcd HTTPS port")
	var s scraper
	flag.StringVar(&s.name, "upstream-server-name", "localhost", "DNS name on the etcd certificate")
	flag.StringVar(&s.files.ca, "etcd-ca", "", "Trusted CA bundle (PEM)")
	flag.StringVar(&s.files.cert, "etcd-cert", "", "Client certificate chain (PEM)")
	flag.StringVar(&s.files.key, "etcd-key", "", "Client private key (PEM)")
	flag.Parse()
	if s.files.ca == "" || s.files.cert == "" || s.files.key == "" {
		log.Fatal("-etcd-ca, -etcd-cert and -etcd-key are required")
	}
	s.target = url.URL{Scheme: "https", Host: net.JoinHostPort(*host, strconv.Itoa(*port))}
	if err := s.reload(); err != nil {
		log.Fatal(err)
	}
	go func() {
		ticker := time.NewTicker(time.Second)
		for range ticker.C {
			if err := s.reload(); err != nil {
				log.Printf("keeping previous TLS configuration: %v", err)
			}
		}
	}()
	server := http.Server{Addr: ":" + strconv.Itoa(*listen), Handler: &s, ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}
