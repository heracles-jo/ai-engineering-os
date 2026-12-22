package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"io"
	"log/slog"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// browserPair writes a throw-away self-signed certificate and its key, as
// the Compose script's openssl does: cert.pem, and key.pem with mode 0600.
// change alters the certificate before it is signed.
func browserPair(t *testing.T, change func(*x509.Certificate)) (certFile, keyFile string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "localhost"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     []string{"localhost"},
		IPAddresses:  []net.IP{net.IPv4(127, 0, 0, 1)},
	}
	if change != nil {
		change(template)
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	pkcs8, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	certFile, keyFile = filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem")
	if err := os.WriteFile(certFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyFile, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8}), 0o600); err != nil {
		t.Fatal(err)
	}
	return certFile, keyFile
}

func browserOptions(certFile, keyFile string) serveOptions {
	return serveOptions{browserCert: certFile, browserKey: keyFile, publicOrigin: "https://127.0.0.1:8080"}
}

// wantBrowserTLSRefused: the options are refused with the words want, and
// the error holds nothing of the key.
func wantBrowserTLSRefused(t *testing.T, o serveOptions, want string) {
	t.Helper()
	cfg, err := o.browserTLS()
	if err == nil || cfg != nil {
		t.Fatalf("browserTLS accepted what it must refuse (want an error with %q)", want)
	}
	if !strings.Contains(err.Error(), want) || strings.Contains(err.Error(), "BEGIN") {
		t.Fatalf("browserTLS: %v, want an error with %q and no PEM", err, want)
	}
}

// The pair every refusal below departs from in one property is accepted,
// for the IP address and for the name, and nothing older than TLS 1.2 is
// configured.
func TestBrowserTLSAcceptsAValidPair(t *testing.T) {
	certFile, keyFile := browserPair(t, nil)
	for _, origin := range []string{"https://127.0.0.1:8080", "https://localhost:8443"} {
		o := browserOptions(certFile, keyFile)
		o.publicOrigin = origin
		cfg, err := o.browserTLS()
		if err != nil || cfg == nil {
			t.Fatalf("%s: browserTLS = %v, %v", origin, cfg, err)
		}
		if cfg.MinVersion != tls.VersionTLS12 || len(cfg.Certificates) != 1 {
			t.Fatalf("%s: MinVersion %#x, %d certificates", origin, cfg.MinVersion, len(cfg.Certificates))
		}
	}
}

// ADR-025: the key file is readable by its owner only.
func TestBrowserTLSRefusesAKeyOthersCanRead(t *testing.T) {
	certFile, keyFile := browserPair(t, nil)
	for _, mode := range []os.FileMode{0o644, 0o640, 0o604} {
		if err := os.Chmod(keyFile, mode); err != nil {
			t.Fatal(err)
		}
		wantBrowserTLSRefused(t, browserOptions(certFile, keyFile), "0600")
	}
	// A link to a private key is not a private key file.
	link := filepath.Join(filepath.Dir(keyFile), "link.pem")
	if err := os.Chmod(keyFile, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(keyFile, link); err != nil {
		t.Fatal(err)
	}
	if cfg, err := browserOptions(certFile, link).browserTLS(); err == nil || cfg != nil {
		t.Fatal("browserTLS accepted a symlink as the key file")
	}
}

// ADR-025: the key is the certificate's.
func TestBrowserTLSRefusesAKeyOfAnotherCertificate(t *testing.T) {
	certFile, _ := browserPair(t, nil)
	_, otherKey := browserPair(t, nil)
	wantBrowserTLSRefused(t, browserOptions(certFile, otherKey), "invalid browser key pair")
}

// ADR-025: the certificate names the host of --public-origin.
func TestBrowserTLSRefusesACertificateForAnotherHost(t *testing.T) {
	certFile, keyFile := browserPair(t, nil)
	o := browserOptions(certFile, keyFile)
	o.publicOrigin = "https://console.example"
	wantBrowserTLSRefused(t, o, "wrong host")

	certFile, keyFile = browserPair(t, func(c *x509.Certificate) {
		c.DNSNames, c.IPAddresses = []string{"console.example"}, nil
	})
	wantBrowserTLSRefused(t, browserOptions(certFile, keyFile), "wrong host")
}

// ADR-025: the certificate is valid now. The last second of the validity
// period is tested by its neighbours only: a certificate that ended an hour
// ago, and one that begins in an hour.
func TestBrowserTLSRefusesAnExpiredCertificate(t *testing.T) {
	certFile, keyFile := browserPair(t, func(c *x509.Certificate) {
		c.NotBefore, c.NotAfter = time.Now().Add(-48*time.Hour), time.Now().Add(-time.Hour)
	})
	wantBrowserTLSRefused(t, browserOptions(certFile, keyFile), "expired")
}

func TestBrowserTLSRefusesACertificateNotYetValid(t *testing.T) {
	certFile, keyFile := browserPair(t, func(c *x509.Certificate) {
		c.NotBefore, c.NotAfter = time.Now().Add(time.Hour), time.Now().Add(48*time.Hour)
	})
	wantBrowserTLSRefused(t, browserOptions(certFile, keyFile), "not yet valid")
}

// startBrowser serves handler with the functions serve uses (browserServer
// and serveBrowser) on a loopback port and returns host:port.
func startBrowser(t *testing.T, cfg *tls.Config, handler http.Handler) string {
	t.Helper()
	srv := browserServer(context.Background(), "127.0.0.1:0", handler, cfg, slog.New(slog.DiscardHandler))
	bound, done := make(chan net.Addr, 1), make(chan error, 1)
	go func() { done <- serveBrowser(srv, net.Listen, func(addr net.Addr) { bound <- addr }) }()
	t.Cleanup(func() {
		_ = srv.Close()
		if err := <-done; err != http.ErrServerClosed {
			t.Errorf("serveBrowser ended with %v", err)
		}
	})
	select {
	case addr := <-bound:
		return addr.String()
	case <-time.After(10 * time.Second):
		t.Fatal("the browser listener did not start")
		return ""
	}
}

// trusting returns a client that trusts the certificate in certFile and
// nothing else, and makes a new connection for every request.
func trusting(t *testing.T, certFile string) *http.Client {
	t.Helper()
	certPEM, err := os.ReadFile(certFile)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(certPEM) {
		t.Fatal("the test certificate is not PEM")
	}
	return &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{
		TLSClientConfig: &tls.Config{RootCAs: roots}, DisableKeepAlives: true}}
}

// The command itself: serve, given a certificate, opens the listener of the
// console and the browser API over TLS and nothing else. The database is
// not there (the pool connects lazily and /readyz would say so): /healthz
// answers without it. This is the path the helpers above do not cover: the
// options reaching the listener inside serve.
func TestServeOpensTheBrowserListenerOverTLSOnly(t *testing.T) {
	t.Setenv(envAppDatabaseURL, "postgres://aeos@127.0.0.1:1/aeos?sslmode=disable&connect_timeout=1")
	certFile, keyFile := browserPair(t, nil)
	bound := make(chan net.Addr, 1)
	o := serveOptions{
		addr: "127.0.0.1:0", publicOrigin: "https://127.0.0.1", browserCert: certFile, browserKey: keyFile,
		listening: func(addr net.Addr) { bound <- addr },
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	done := make(chan error, 1)
	go func() { done <- serve(ctx, o) }()
	var addr string
	select {
	case a := <-bound:
		addr = a.String()
	case err := <-done:
		t.Fatalf("serve ended before it listened: %v", err)
	case <-time.After(15 * time.Second):
		t.Fatal("serve did not open the browser listener")
	}

	status, body, err := get(t, trusting(t, certFile), "https://"+addr+"/healthz")
	if err != nil || status != http.StatusOK {
		t.Fatalf("HTTPS /healthz with the certificate trusted: %d %q, %v", status, body, err)
	}
	plain := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}}
	status, body, err = get(t, plain, "http://"+addr+"/healthz")
	if err != nil || status != http.StatusBadRequest || strings.Contains(body, "ok") {
		t.Fatalf("plain HTTP /healthz: %d %q, %v; want 400 from the TLS listener", status, body, err)
	}
	other, _ := browserPair(t, nil)
	if _, _, err := get(t, trusting(t, other), "https://"+addr+"/healthz"); err == nil {
		t.Fatal("a client that trusts another certificate connected")
	}

	stop()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("serve ended with %v", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("serve did not stop")
	}
}

// serve refuses a certificate it must not use before it opens anything: it
// does not fall back to plain HTTP, and it does not need the database to say
// so.
func TestServeRefusesABadBrowserCertificate(t *testing.T) {
	t.Setenv(envAppDatabaseURL, "postgres://aeos@127.0.0.1:1/aeos?sslmode=disable&connect_timeout=1")
	certFile, keyFile := browserPair(t, func(c *x509.Certificate) {
		c.NotBefore, c.NotAfter = time.Now().Add(-48*time.Hour), time.Now().Add(-time.Hour)
	})
	ctx, stop := context.WithTimeout(context.Background(), 5*time.Second)
	defer stop()
	o := serveOptions{addr: "127.0.0.1:0", publicOrigin: "https://127.0.0.1", browserCert: certFile, browserKey: keyFile,
		listening: func(addr net.Addr) { t.Errorf("serve listened on %s with an expired certificate", addr) }}
	if err := serve(ctx, o); err == nil || !strings.Contains(err.Error(), "browser certificate") {
		t.Fatalf("serve with an expired certificate: %v, want the certificate refused", err)
	}
}

func get(t *testing.T, client *http.Client, url string) (int, string, error) {
	t.Helper()
	resp, err := client.Get(url)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(body), nil
}

// ADR-025: with a certificate the browser listener speaks TLS and nothing
// else. A client that trusts that certificate reaches the handler over TLS
// 1.2 or later; a plain HTTP request never reaches it; a client that does
// not trust the certificate, or offers only TLS 1.1, gets no connection.
func TestBrowserListenerServesOnlyTLS(t *testing.T) {
	certFile, keyFile := browserPair(t, nil)
	cfg, err := browserOptions(certFile, keyFile).browserTLS()
	if err != nil {
		t.Fatal(err)
	}
	const reached = "handler reached"
	overTLS := make(chan bool, 8)
	addr := startBrowser(t, cfg, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		overTLS <- r.TLS != nil
		_, _ = io.WriteString(w, reached)
	}))

	roots := trusting(t, certFile).Transport.(*http.Transport).TLSClientConfig.RootCAs
	client := func(c *tls.Config) *http.Client {
		return &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{TLSClientConfig: c, DisableKeepAlives: true}}
	}

	status, body, err := get(t, client(&tls.Config{RootCAs: roots}), "https://"+addr+"/")
	if err != nil || status != http.StatusOK || body != reached {
		t.Fatalf("HTTPS with the certificate trusted: %d %q, %v", status, body, err)
	}
	if !<-overTLS {
		t.Fatal("the handler was reached without TLS")
	}

	status, body, err = get(t, client(nil), "http://"+addr+"/")
	if err != nil || status != http.StatusBadRequest || strings.Contains(body, reached) {
		t.Fatalf("plain HTTP to the TLS listener: %d %q, %v; want 400 from the listener itself", status, body, err)
	}
	if _, _, err := get(t, client(&tls.Config{RootCAs: x509.NewCertPool()}), "https://"+addr+"/"); err == nil {
		t.Fatal("a client that does not trust the certificate connected")
	}
	old := &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS10, MaxVersion: tls.VersionTLS11}
	if _, _, err := get(t, client(old), "https://"+addr+"/"); err == nil {
		t.Fatal("a TLS 1.1 client connected")
	}
	select {
	case <-overTLS:
		t.Fatal("a refused request reached the handler")
	default:
	}
}

// Without a certificate the listener is the plain one of the loopback and
// proxy modes, as before.
func TestBrowserListenerWithoutACertificateIsPlain(t *testing.T) {
	addr := startBrowser(t, nil, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.TLS != nil {
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	client := &http.Client{Timeout: 5 * time.Second}
	if status, _, err := get(t, client, "http://"+addr+"/"); err != nil || status != http.StatusOK {
		t.Fatalf("plain HTTP without a certificate: %d, %v", status, err)
	}
}

// What a client does wrong in the handshake stays below the info level; a
// panic in a handler is an error; no line of net/http reaches the log, since
// it can quote what the caller sent.
func TestBrowserErrorsLogTheKindOnly(t *testing.T) {
	var logs bytes.Buffer
	w := browserErrors{slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))}
	for line, level := range map[string]string{
		"http: TLS handshake error from 127.0.0.1:1: remote error: tls: unknown certificate \"secret\"\n": "DEBUG",
		"http2: server: error reading preface from client 127.0.0.1:1: bogus greeting \"secret\"\n":       "DEBUG",
		"http: panic serving 127.0.0.1:1: secret\ngoroutine 1 [running]:\n":                               "ERROR",
		"http2: panic serving 127.0.0.1:1: secret\ngoroutine 1 [running]:\n":                              "ERROR",
		"http: Accept error: secret; retrying in 5ms\n":                                                   "WARN",
	} {
		logs.Reset()
		if n, err := w.Write([]byte(line)); n != len(line) || err != nil {
			t.Fatalf("Write = %d, %v", n, err)
		}
		got := logs.String()
		if !strings.Contains(got, `"level":"`+level+`"`) || strings.Contains(got, "secret") || strings.Contains(got, "127.0.0.1") {
			t.Errorf("%q is logged as %s, want level %s and nothing of the line", line, got, level)
		}
	}
}

// An empty address is the port of the scheme: never the plain port for a
// server that has a certificate.
func TestBrowserAddrDefaultsToThePortOfItsScheme(t *testing.T) {
	for _, c := range []struct {
		addr string
		tls  *tls.Config
		want string
	}{
		{"127.0.0.1:8080", nil, "127.0.0.1:8080"},
		{"127.0.0.1:8080", &tls.Config{}, "127.0.0.1:8080"},
		{"", nil, ":http"},
		{"", &tls.Config{}, ":https"},
	} {
		if got := browserAddr(&http.Server{Addr: c.addr, TLSConfig: c.tls}); got != c.want {
			t.Errorf("address %q, TLS %v: listens on %q, want %q", c.addr, c.tls != nil, got, c.want)
		}
	}
}

// serveBrowser asks for that address (browserAddr), not for the server's own
// when it is empty, and gives back what listening failed with.
func TestServeBrowserListensOnTheAddressOfItsScheme(t *testing.T) {
	refused := errors.New("not in a test")
	for _, c := range []struct {
		addr string
		tls  *tls.Config
		want string
	}{
		{"", &tls.Config{}, ":https"},
		{"", nil, ":http"},
		{"127.0.0.1:8080", &tls.Config{}, "127.0.0.1:8080"},
	} {
		var asked []string
		err := serveBrowser(&http.Server{Addr: c.addr, TLSConfig: c.tls}, func(network, address string) (net.Listener, error) {
			asked = append(asked, network+" "+address)
			return nil, refused
		}, nil)
		if err != refused || len(asked) != 1 || asked[0] != "tcp "+c.want {
			t.Errorf("address %q, TLS %v: asked for %q and ended with %v, want one listen on %q and its error",
				c.addr, c.tls != nil, asked, err, "tcp "+c.want)
		}
	}
}
