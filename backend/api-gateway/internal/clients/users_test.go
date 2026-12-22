package clients

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	userv1 "github.com/gostream-org/gostream/contracts/gen/user/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/status"
)

type protected struct {
	userv1.UnimplementedUserServiceServer
}

func (protected) GetMe(context.Context, *userv1.GetMeRequest) (*userv1.GetMeResponse, error) {
	return nil, status.Error(codes.Unauthenticated, "missing token")
}

func TestTLSProbe(t *testing.T) {
	now := time.Now()
	for _, tc := range []struct {
		name, host         string
		expired, untrusted bool
	}{
		{"valid", "user-service", false, false}, {"wrong SAN", "other", false, false},
		{"expired", "user-service", true, false}, {"unknown CA", "user-service", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
			if err != nil {
				t.Fatal(err)
			}
			ca := &x509.Certificate{SerialNumber: big.NewInt(1), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour)}
			caDER, err := x509.CreateCertificate(rand.Reader, ca, ca, &key.PublicKey, key)
			if err != nil {
				t.Fatal(err)
			}
			caFile := filepath.Join(t.TempDir(), "ca.pem")
			if err := os.WriteFile(caFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER}), 0600); err != nil {
				t.Fatal(err)
			}
			if tc.untrusted {
				key, err = ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
				if err != nil {
					t.Fatal(err)
				}
			}
			leaf := &x509.Certificate{SerialNumber: big.NewInt(2), DNSNames: []string{tc.host}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour)}
			if tc.expired {
				leaf.NotAfter = now.Add(-time.Minute)
			}
			serverKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
			if err != nil {
				t.Fatal(err)
			}
			der, err := x509.CreateCertificate(rand.Reader, leaf, ca, &serverKey.PublicKey, key)
			if err != nil {
				t.Fatal(err)
			}
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			srv := grpc.NewServer(grpc.Creds(credentials.NewTLS(&tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: serverKey}}})))
			userv1.RegisterUserServiceServer(srv, protected{})
			go srv.Serve(listener)
			defer srv.Stop()
			conn, err := Connect(listener.Addr().String(), caFile)
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			err = Probe(t.Context(), userv1.NewUserServiceClient(conn))
			if (err == nil) != (tc.name == "valid") {
				t.Fatalf("unexpected probe result %v", err)
			}
		})
	}
}
