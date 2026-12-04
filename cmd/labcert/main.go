// labcert создаёт только файлы изолированной учебной PKI; не изменяет хранилища сертификатов ОС.
package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"flag"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"time"
)

func generate(directory, serverIP, clientIP string) error {
	for _, value := range []string{serverIP, clientIP} {
		ip := net.ParseIP(value)
		if ip == nil || ip.To4() == nil || (!ip.IsPrivate() && !ip.IsLoopback()) {
			return errors.New("нужны частные или loopback IPv4")
		}
	}
	if err := os.Mkdir(directory, 0700); err != nil {
		return err
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	now := time.Now()
	caTemplate := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "ftsr.inc isolated laboratory"}, NotBefore: now.Add(-time.Minute), NotAfter: now.AddDate(0, 0, 7), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature}
	caDER, err := x509.CreateCertificate(rand.Reader, caTemplate, caTemplate, &key.PublicKey, key)
	if err != nil {
		return err
	}
	ca, err := x509.ParseCertificate(caDER)
	if err != nil {
		return err
	}
	write := func(name string, b []byte) error {
		file, err := os.OpenFile(filepath.Join(directory, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		_, err = file.Write(b)
		ce := file.Close()
		if err != nil {
			return err
		}
		return ce
	}
	if err = write("ca.pem", pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER})); err != nil {
		return err
	}
	pins := map[string]string{}
	for i, role := range []string{"server", "client"} {
		ip := serverIP
		if role == "client" {
			ip = clientIP
		}
		leafKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			return err
		}
		template := &x509.Certificate{SerialNumber: big.NewInt(int64(i + 2)), Subject: pkix.Name{CommonName: "ftsr.inc " + role}, NotBefore: now.Add(-time.Minute), NotAfter: now.AddDate(0, 0, 7), IPAddresses: []net.IP{net.ParseIP(ip)}, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth}}
		der, err := x509.CreateCertificate(rand.Reader, template, ca, &leafKey.PublicKey, key)
		if err != nil {
			return err
		}
		private, err := x509.MarshalPKCS8PrivateKey(leafKey)
		if err != nil {
			return err
		}
		if err = write(role+".pem", pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})); err != nil {
			return err
		}
		if err = write(role+"-key.pem", pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: private})); err != nil {
			return err
		}
		sum := sha256.Sum256(der)
		pins[role+"_sha256"] = hex.EncodeToString(sum[:])
	}
	b, err := json.MarshalIndent(pins, "", "  ")
	if err != nil {
		return err
	}
	return write("pins.json", b)
}
func main() {
	directory := flag.String("out", "data/lab-certs", "Новый, ещё не существующий каталог")
	serverIP := flag.String("server-ip", "127.0.0.1", "Частный IPv4 Server")
	clientIP := flag.String("client-ip", "127.0.0.1", "Частный IPv4 Client")
	flag.Parse()
	if err := generate(*directory, *serverIP, *clientIP); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
