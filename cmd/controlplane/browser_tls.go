package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"log"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/heracles-jo/ai-engineering-os/internal/keyfile"
)

// browserTLS is independent of the gateway and its Worker CA. No files
// means the existing loopback or operator-managed proxy configuration.
func (o serveOptions) browserTLS() (*tls.Config, error) {
	if o.browserCert == "" && o.browserKey == "" {
		return nil, nil
	}
	u, err := url.Parse(o.publicOrigin)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || o.browserCert == "" || o.browserKey == "" {
		return nil, errors.New("browser TLS requires --tls-cert, --tls-key and an HTTPS --public-origin")
	}
	key, err := keyfile.Read(o.browserKey)
	if err != nil {
		return nil, err
	}
	cert, err := os.ReadFile(o.browserCert)
	if err != nil {
		return nil, err
	}
	pair, err := tls.X509KeyPair(cert, key)
	if err != nil {
		return nil, errors.New("invalid browser key pair")
	}
	leaf, err := x509.ParseCertificate(pair.Certificate[0])
	now := time.Now()
	if err != nil || leaf.VerifyHostname(u.Hostname()) != nil || now.Before(leaf.NotBefore) || !now.Before(leaf.NotAfter) {
		return nil, errors.New("browser certificate expired, not yet valid or wrong host")
	}
	return &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{pair}}, nil
}

// The Compose probe trusts only its own certificate, uses no proxy, and
// never follows redirects. No credentials are needed for /readyz.
func newProbeCmd() *cobra.Command {
	return &cobra.Command{
		Use: "probe CERT", Short: "Check the local Compose HTTPS server", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			roots := x509.NewCertPool()
			data, err := os.ReadFile(args[0])
			if err != nil || !roots.AppendCertsFromPEM(data) {
				return errors.New("invalid browser certificate")
			}
			client := &http.Client{
				Timeout:       2 * time.Second,
				Transport:     &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}},
				CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
			}
			resp, err := client.Get("https://127.0.0.1:8080/readyz")
			if err != nil {
				return err
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				return errors.New("not ready")
			}
			return nil
		},
	}
}

// browserServer is the listener of the console and the browser API. Every
// request lives in the requests context, so that what is left when the
// server has stopped waiting can be given up.
func browserServer(requests context.Context, addr string, api http.Handler, tlsConfig *tls.Config, logger *slog.Logger) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           api,
		TLSConfig:         tlsConfig,
		ErrorLog:          log.New(browserErrors{logger}, "", 0),
		BaseContext:       func(net.Listener) context.Context { return requests },
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

// browserAddr is the address serveBrowser listens on: the server's, or, when
// that is empty, the port of its scheme, as ListenAndServe and
// ListenAndServeTLS have it.
func browserAddr(srv *http.Server) string {
	switch {
	case srv.Addr != "":
		return srv.Addr
	case srv.TLSConfig != nil:
		return ":https"
	default:
		return ":http"
	}
}

// serveBrowser listens with listen (net.Listen, but for a test that looks at
// the address asked for) on the server's address (browserAddr) and serves
// until the server stops. A server that was given a certificate speaks TLS
// only: there is no plain HTTP beside it. listening, when not nil, is told
// the address that was bound.
func serveBrowser(srv *http.Server, listen func(network, address string) (net.Listener, error), listening func(net.Addr)) error {
	ln, err := listen("tcp", browserAddr(srv))
	if err != nil {
		return err
	}
	if listening != nil {
		listening(ln.Addr())
	}
	if srv.TLSConfig != nil {
		return srv.ServeTLS(ln, "", "")
	}
	return srv.Serve(ln)
}

// browserErrors is where the HTTP server of the browser listener writes. The
// line can hold caller input, so only its kind is logged. A failed handshake
// or HTTP/2 framing error is the client's doing (a browser that does not
// trust the certificate fails one per connection): debug, as on the gateway
// (ADR-013). A panic in a handler is this server's fault: an error, whether
// net/http reports it for HTTP/1 ("http: panic serving") or for HTTP/2
// ("http2: panic serving"), so that case is looked at first.
type browserErrors struct{ logger *slog.Logger }

func (e browserErrors) Write(line []byte) (int, error) {
	switch text := string(line); {
	case strings.HasPrefix(text, "http: panic serving"), strings.HasPrefix(text, "http2: panic serving"):
		e.logger.Error("browser listener: panic serving")
	case strings.HasPrefix(text, "http: TLS handshake error"), strings.HasPrefix(text, "http2: "):
		e.logger.Debug("browser connection error")
	default:
		e.logger.Warn("browser listener error")
	}
	return len(line), nil
}
