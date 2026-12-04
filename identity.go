package turborel

// A client certificate and its key held in memory [CLIENT A certificate
// held in memory], presented in place of the files tls_certificate and
// tls_key name, as one read from the platform's keychain or given by a
// credential helper for a short time. No setting, URI, service file or
// environment variable names one, as each is text a program may show or
// log, and nothing writes its key to a file.

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
)

// Identity is a client certificate chain and its private key, held in
// memory, which a connection by settings presents in place of the files
// tls_certificate and tls_key name. Its string never shows the key.
type Identity struct {
	pair tls.Certificate
	cn   string
}

// IdentityFromPEM is the identity of the PEM certificate chain, the
// client's own certificate first, and the PEM private key, PKCS #8, PKCS
// #1 or SEC1. A chain of no certificate, a key that cannot be read, a
// certificate not of X.509, or a key that is not the certificate's is
// refused (SQLSTATE 08001). The program may wipe its own copies at once.
func IdentityFromPEM(chain, key []byte) (*Identity, error) {
	pair, err := tls.X509KeyPair(chain, key)
	if err != nil {
		return nil, invalid("the certificate and key held in memory cannot be presented: " + err.Error())
	}

	leaf, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil {
		return nil, invalid("the certificate held in memory is not of X.509: " + err.Error())
	}

	pair.Leaf = leaf

	return &Identity{pair: pair, cn: leaf.Subject.CommonName}, nil
}

// IdentityFromDER is IdentityFromPEM of DER: each certificate of the
// chain, and the key.
func IdentityFromDER(chain [][]byte, key []byte) (*Identity, error) {
	certificates := make([]byte, 0, len(chain)*pemPerCertificate)
	for _, der := range chain {
		certificates = append(certificates, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})...)
	}

	block := pem.EncodeToMemory(&pem.Block{Type: keyBlockOf(key), Bytes: key})
	defer clear(block)

	return IdentityFromPEM(certificates, block)
}

// pemPerCertificate is about the PEM bytes of one certificate, to make
// room for a chain's.
const pemPerCertificate = 1024

// keyBlockOf gives the PEM block type of the DER private key key.
func keyBlockOf(key []byte) string {
	if _, err := x509.ParsePKCS1PrivateKey(key); err == nil {
		return "RSA PRIVATE KEY"
	}

	if _, err := x509.ParseECPrivateKey(key); err == nil {
		return "EC PRIVATE KEY"
	}

	return "PRIVATE KEY"
}

// String names the identity by its certificate's common name, never its
// key.
func (i *Identity) String() string { return "Identity(CN=" + i.cn + ")" }

// GoString is String.
func (i *Identity) GoString() string { return i.String() }
