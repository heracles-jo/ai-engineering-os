package main

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"os"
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

// TLS errors and handler panics can contain caller input.
type browserErrors struct{ logger *slog.Logger }

func (e browserErrors) Write(line []byte) (int, error) {
	e.logger.Warn("browser listener error")
	return len(line), nil
}
