package relayclient

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"os"
)

// TLSWithCA prepares TLS with platform roots and an optional PEM CA file.
func TLSWithCA(path string) (*tls.Config, error) {
	cfg := &tls.Config{MinVersion: tls.VersionTLS12}
	if path == "" {
		return cfg, nil
	}
	roots, err := x509.SystemCertPool()
	if err != nil || roots == nil {
		roots = x509.NewCertPool()
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if !roots.AppendCertsFromPEM(data) {
		return nil, errors.New("CA file contains no certificates")
	}
	cfg.RootCAs = roots
	return cfg, nil
}
