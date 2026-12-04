package transport

import (
	"complex/internal/model"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"net"
	"os"
)

// Laboratory содержит пути локально зарегистрированных сертификатов и точный SHA-256 доверенного peer.
type Laboratory struct {
	CertFile   string
	KeyFile    string
	CAFile     string
	PeerSHA256 string
}

// ValidateLaboratoryAddress разрешает только числовой loopback или частный IPv4 лаборатории.
func ValidateLaboratoryAddress(address string) error {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	ip := net.ParseIP(host)
	if ip == nil || ip.To4() == nil || (!ip.IsLoopback() && !ip.IsPrivate()) {
		return errors.New("нужен частный IPv4 лаборатории")
	}
	return model.ValidatePort(port)
}

// TLSConfig требует CA-проверку, TLS 1.3 и совпадение заранее зарегистрированного сертификата.
func (l Laboratory) TLSConfig(server bool, address string) (*tls.Config, error) {
	pin, err := hex.DecodeString(l.PeerSHA256)
	if err != nil || len(pin) != sha256.Size {
		return nil, errors.New("нужен SHA-256 доверенного сертификата")
	}
	cert, err := tls.LoadX509KeyPair(l.CertFile, l.KeyFile)
	if err != nil {
		return nil, err
	}
	ca, err := os.ReadFile(l.CAFile)
	if err != nil {
		return nil, err
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(ca) {
		return nil, errors.New("неправильный CA")
	}
	cfg := &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{cert}, RootCAs: pool, ClientCAs: pool}
	if server {
		cfg.ClientAuth = tls.RequireAndVerifyClientCert
	} else {
		host, _, err := net.SplitHostPort(address)
		if err != nil {
			return nil, err
		}
		cfg.ServerName = host
	}
	cfg.VerifyConnection = func(cs tls.ConnectionState) error {
		if len(cs.PeerCertificates) == 0 {
			return errors.New("нет сертификата peer")
		}
		sum := sha256.Sum256(cs.PeerCertificates[0].Raw)
		if subtle.ConstantTimeCompare(sum[:], pin) != 1 {
			return errors.New("сертификат не зарегистрирован")
		}
		return nil
	}
	return cfg, nil
}

// CallLaboratory использует тот же типизированный обмен поверх взаимного TLS.
func CallLaboratory(ctx context.Context, address, token, op string, args model.Args, l Laboratory) (model.Response, error) {
	if err := ValidateLaboratoryAddress(address); err != nil {
		return model.Response{}, err
	}
	cfg, err := l.TLSConfig(false, address)
	if err != nil {
		return model.Response{}, err
	}
	r, err := newRequest(token, op, args)
	if err != nil {
		return model.Response{}, err
	}
	return sendWith(ctx, address, r, func(ctx context.Context, address string) (net.Conn, error) {
		return (&tls.Dialer{Config: cfg}).DialContext(ctx, "tcp4", address)
	})
}
