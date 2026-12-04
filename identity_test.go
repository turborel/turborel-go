package turborel

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"strings"
	"testing"
	"time"
)

// selfSigned makes a certificate of common name cn and its key, as DER.
func selfSigned(t *testing.T, cn string) ([]byte, []byte) {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: cn},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
	}

	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}

	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}

	return der, keyDER
}

// TestIdentityHeldInMemory makes identities of certificates and keys held
// in memory.
//
// Verifies: [CLIENT A certificate held in memory] a chain and key of PEM
// or of DER make an identity, presented by settings in place of the
// files, proving the user by certificate; its string names its common
// name, never its key; a chain of none, a key that cannot be read, or a
// key not the certificate's is refused (SQLSTATE 08001) [CLIENT
// Connecting].
func TestIdentityHeldInMemory(t *testing.T) {
	t.Parallel()

	cert, key := selfSigned(t, "ann")
	_, otherKey := selfSigned(t, "bob")

	fromDER, err := IdentityFromDER([][]byte{cert}, key)
	if err != nil || fromDER.String() != "Identity(CN=ann)" || strings.Contains(fromDER.GoString(), "PRIVATE") {
		t.Fatalf("an identity of DER gave %v, %v", fromDER, err)
	}

	chainPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: key})

	if _, err := IdentityFromPEM(chainPEM, keyPEM); err != nil {
		t.Error(err)
	}

	for _, refused := range []func() error{
		func() error { _, err := IdentityFromDER(nil, key); return err },
		func() error { _, err := IdentityFromDER([][]byte{cert}, []byte("no key")); return err },
		func() error { _, err := IdentityFromDER([][]byte{cert}, otherKey); return err },
	} {
		assertUnable(t, "an identity", refused())
	}

	s := mustSettings(t, "turborel://ann@b/?tls_mode=require")
	s.HasPassword, s.Passfile, s.TLS.Identity = false, "", fromDER

	mechanism, err := s.proof(s.Hosts[0], TLS("b:1", "b", nil))
	if _, ok := mechanism.(Certificate); err != nil || !ok {
		t.Errorf("an identity proved by %v, %v", mechanism, err)
	}

	config, err := s.tlsConfig()
	if err != nil || len(config.Certificates) != 1 || config.Certificates[0].Leaf.Subject.CommonName != "ann" {
		t.Errorf("the identity was not presented: %v", err)
	}
}
