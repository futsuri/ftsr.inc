package transport

import (
	"complex/internal/model"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMutualTLSRegisteredPeer(t *testing.T) {
	directory := t.TempDir()
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	caTemplate := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Complex test CA"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature}
	caDER, err := x509.CreateCertificate(rand.Reader, caTemplate, caTemplate, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	ca, err := x509.ParseCertificate(caDER)
	if err != nil {
		t.Fatal(err)
	}
	caFile := filepath.Join(directory, "ca.pem")
	if err = os.WriteFile(caFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER}), 0600); err != nil {
		t.Fatal(err)
	}
	create := func(name string, serial int64) (Laboratory, string) {
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		template := &x509.Certificate{SerialNumber: big.NewInt(serial), Subject: pkix.Name{CommonName: name}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth}, IPAddresses: []net.IP{net.ParseIP("127.0.0.1")}}
		der, err := x509.CreateCertificate(rand.Reader, template, ca, &key.PublicKey, caKey)
		if err != nil {
			t.Fatal(err)
		}
		pk, err := x509.MarshalECPrivateKey(key)
		if err != nil {
			t.Fatal(err)
		}
		certFile := filepath.Join(directory, name+".pem")
		keyFile := filepath.Join(directory, name+"-key.pem")
		if err = os.WriteFile(certFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0600); err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(keyFile, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: pk}), 0600); err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(der)
		return Laboratory{CertFile: certFile, KeyFile: keyFile, CAFile: caFile}, hex.EncodeToString(sum[:])
	}
	serverConfig, serverPin := create("server", 2)
	clientConfig, clientPin := create("client", 3)
	serverConfig.PeerSHA256 = clientPin
	clientConfig.PeerSHA256 = serverPin
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := serverConfig.TLSConfig(true, l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	listener := tls.NewListener(l, cfg)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- New(listener, strings.Repeat("a", 64), model.New("TLS DEMO").Execute).Serve(ctx) }()
	defer func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	}()
	out, err := CallLaboratory(ctx, l.Addr().String(), strings.Repeat("a", 64), "N12", model.Args{}, clientConfig)
	if err != nil || !out.OK || out.State.Name != "TLS DEMO" {
		t.Fatalf("TLS %+v %v", out, err)
	}
	bad := clientConfig
	bad.PeerSHA256 = strings.Repeat("0", 64)
	if _, err = CallLaboratory(ctx, l.Addr().String(), strings.Repeat("a", 64), "N12", model.Args{}, bad); err == nil {
		t.Fatal("wrong server pin accepted")
	}
	stranger, _ := create("stranger", 4)
	stranger.PeerSHA256 = serverPin
	if _, err = CallLaboratory(ctx, l.Addr().String(), strings.Repeat("a", 64), "N12", model.Args{}, stranger); err == nil {
		t.Fatal("unregistered client accepted")
	}
	if _, err = CallLaboratory(ctx, "8.8.8.8:443", strings.Repeat("a", 64), "N12", model.Args{}, clientConfig); err == nil {
		t.Fatal("public address allowed")
	}
	bad = clientConfig
	bad.PeerSHA256 = ""
	if _, err = bad.TLSConfig(false, l.Addr().String()); err == nil {
		t.Fatal("implicit trust")
	}
}
