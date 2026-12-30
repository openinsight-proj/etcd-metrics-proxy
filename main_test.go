package main

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func TestScrape(t *testing.T) {
	upstream := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusPartialContent)
		if _, err := fmt.Fprint(w, r.URL.RequestURI()); err != nil {
			t.Errorf("writing upstream response: %v", err)
		}
	}))
	upstream.TLS = &tls.Config{ClientAuth: tls.RequireAnyClientCert}
	upstream.StartTLS()
	defer upstream.Close()
	target, err := url.Parse(upstream.URL)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	s := scraper{target: *target, name: "example.com", files: credentials{
		ca: filepath.Join(dir, "ca"), cert: filepath.Join(dir, "cert"), key: filepath.Join(dir, "key"),
	}}
	if s.reload() == nil {
		t.Fatal("started without credentials")
	}
	write := func(path string, data []byte) {
		t.Helper()
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	// Reuse the test server's key pair as the client identity.
	pair := upstream.TLS.Certificates[0]
	key, err := x509.MarshalPKCS8PrivateKey(pair.PrivateKey)
	if err != nil {
		t.Fatal(err)
	}
	cert := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: pair.Certificate[0]})
	write(s.files.ca, cert)
	write(s.files.cert, cert)
	write(s.files.key, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: key}))
	if err := s.reload(); err != nil {
		t.Fatal(err)
	}
	check := func(path string, code int, body string) {
		t.Helper()
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != code || w.Body.String() != body {
			t.Fatalf("%s returned %d %q", path, w.Code, w.Body.String())
		}
	}
	check("/", 200, "ok")
	check("/v3/kv/range", 200, "ok")
	check("/metrics/extra", 200, "ok")
	check("/metrics?x=1", 206, "/metrics?x=1")
	first := s.active.Load()
	if err := s.reload(); err != nil || first != s.active.Load() {
		t.Fatal("unchanged files triggered reload")
	}
	write(s.files.ca, []byte("broken"))
	if s.reload() == nil {
		t.Fatal("accepted invalid CA")
	}
	check("/metrics", 206, "/metrics")
	write(s.files.ca, append(cert, '\n'))
	if err := s.reload(); err != nil || first == s.active.Load() {
		t.Fatal("CA change did not trigger reload")
	}
	check("/metrics", 206, "/metrics")
}
