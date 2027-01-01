package authz_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	inferencev1 "github.com/esenin9426/go-programming/examples/grpc/gen/inference/v1"
	"github.com/esenin9426/go-programming/examples/grpc/inference"
	"github.com/esenin9426/go-programming/examples/security/authz"
)

func TestAllowed(t *testing.T) {
	dev := authz.Principal{ID: "ann", Tenant: "t1", Roles: []string{"developer"}}
	readOnlyKey := dev
	readOnlyKey.Scopes = []string{"kb:read"}
	kbKey := dev
	kbKey.Scopes = []string{"kb:*"}
	viewerWithStar := authz.Principal{Roles: []string{"viewer"}, Scopes: []string{"*"}}

	cases := []struct {
		name string
		p    authz.Principal
		perm authz.Permission
		want bool
	}{
		{"роль даёт право", dev, authz.KBWrite, true},
		{"у роли нет права", dev, authz.KeysManage, false},
		{"область ключа сужает", readOnlyKey, authz.KBWrite, false},
		{"область ключа совпадает", readOnlyKey, authz.KBRead, true},
		{"kb:* покрывает kb:write", kbKey, authz.KBWrite, true},
		{"kb:* не покрывает chat", kbKey, authz.ChatInvoke, false},
		{"ключ не расширяет роль", viewerWithStar, authz.KBWrite, false},
		{"неизвестная роль", authz.Principal{Roles: []string{"root"}}, authz.KBRead, false},
	}
	for _, c := range cases {
		if got := authz.Default.Allowed(c.p, c.perm); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

func TestSameTenant(t *testing.T) {
	ctx := authz.WithPrincipal(t.Context(), authz.Principal{Tenant: "t1"})
	if err := authz.SameTenant(ctx, "t1"); err != nil {
		t.Error(err)
	}
	if err := authz.SameTenant(ctx, "t2"); !errors.Is(err, authz.ErrNotFound) {
		t.Errorf("чужая команда: %v, want ErrNotFound", err)
	}
	if err := authz.SameTenant(authz.WithPrincipal(t.Context(), authz.Principal{}), ""); !errors.Is(err, authz.ErrNotFound) {
		t.Errorf("пустая команда не должна совпадать с пустой: %v", err)
	}
}

func TestRequireHTTP(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {})
	h := authz.Default.Require(authz.KBWrite, ok)
	for _, c := range []struct {
		p    *authz.Principal
		want int
	}{
		{nil, http.StatusUnauthorized},
		{&authz.Principal{Roles: []string{"viewer"}}, http.StatusForbidden},
		{&authz.Principal{Roles: []string{"developer"}}, http.StatusOK},
	} {
		r := httptest.NewRequest(http.MethodPost, "/v1/kb/1/documents", nil)
		if c.p != nil {
			r = r.WithContext(authz.WithPrincipal(r.Context(), *c.p))
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.want {
			t.Errorf("%v: code %d, want %d", c.p, w.Code, c.want)
		}
	}
}

func TestGRPCDenyByDefault(t *testing.T) {
	// Аутентификация (здесь — фиксированный разработчик) кладёт Principal в контекст.
	authn := func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, h grpc.UnaryHandler) (any, error) {
		return h(authz.WithPrincipal(ctx, authz.Principal{Roles: []string{"developer"}}), req)
	}
	methods := map[string]authz.Permission{
		"/inference.v1.InferenceService/Complete": authz.ChatInvoke,
		// IndexDocuments и прочие методы в политику не внесены.
	}
	c := dial(t, nil, nil, grpc.ChainUnaryInterceptor(authn, authz.Default.UnaryInterceptor(methods)))
	if _, err := c.Complete(t.Context(), &inferencev1.CompleteRequest{Prompt: "x"}); err != nil {
		t.Fatalf("Complete: %v", err)
	}
	// Метод, не внесённый в политику, закрыт, даже если сервер его реализует.
	srvMethods := map[string]authz.Permission{}
	c2 := dial(t, nil, nil, grpc.ChainUnaryInterceptor(authn, authz.Default.UnaryInterceptor(srvMethods)))
	if _, err := c2.Complete(t.Context(), &inferencev1.CompleteRequest{Prompt: "x"}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("метод вне политики: %v, want PermissionDenied", err)
	}
}

// --- mTLS между сервисами ---

type pki struct {
	ca     *x509.Certificate
	caKey  *ecdsa.PrivateKey
	caPool *x509.CertPool
}

func newPKI(t *testing.T) *pki {
	t.Helper()
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "test CA"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		IsCA: true, KeyUsage: x509.KeyUsageCertSign, BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	ca, _ := x509.ParseCertificate(der)
	pool := x509.NewCertPool()
	pool.AddCert(ca)
	return &pki{ca, key, pool}
}

// issue выпускает сертификат сервиса с идентичностью spiffe://aiplatform/<name>.
func (p *pki) issue(t *testing.T, name string, usage x509.ExtKeyUsage) tls.Certificate {
	t.Helper()
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	id, _ := url.Parse("spiffe://aiplatform/" + name)
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()), Subject: pkix.Name{CommonName: name},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{usage},
		URIs: []*url.URL{id}, DNSNames: []string{"inference"},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, p.ca, &key.PublicKey, p.caKey)
	if err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}

func dial(t *testing.T, serverTLS, clientTLS *tls.Config, opts ...grpc.ServerOption) inferencev1.InferenceServiceClient {
	t.Helper()
	if serverTLS != nil {
		opts = append(opts, grpc.Creds(credentials.NewTLS(serverTLS)))
	}
	srv := grpc.NewServer(opts...)
	inferencev1.RegisterInferenceServiceServer(srv, &inference.Server{Model: inference.Echo{}})
	lis := bufconn.Listen(1 << 20)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	creds := insecure.NewCredentials()
	if clientTLS != nil {
		creds = credentials.NewTLS(clientTLS)
	}
	conn, err := grpc.NewClient("passthrough:///inference",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
		grpc.WithTransportCredentials(creds))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return inferencev1.NewInferenceServiceClient(conn)
}

func TestMTLSServiceIdentity(t *testing.T) {
	ca := newPKI(t)
	serverTLS := &tls.Config{
		Certificates: []tls.Certificate{ca.issue(t, "inference", x509.ExtKeyUsageServerAuth)},
		ClientAuth:   tls.RequireAndVerifyClientCert, // без сертификата клиента — отказ на рукопожатии
		ClientCAs:    ca.caPool,
		MinVersion:   tls.VersionTLS13,
	}
	identity := authz.ServiceIdentity(map[string][]string{
		"/inference.v1.InferenceService/Complete": {"spiffe://aiplatform/gateway"},
	})
	client := func(name string) *tls.Config {
		cfg := &tls.Config{RootCAs: ca.caPool, ServerName: "inference", MinVersion: tls.VersionTLS13}
		if name != "" {
			cfg.Certificates = []tls.Certificate{ca.issue(t, name, x509.ExtKeyUsageClientAuth)}
		}
		return cfg
	}
	req := &inferencev1.CompleteRequest{Prompt: "привет"}

	gw := dial(t, serverTLS, client("gateway"), grpc.UnaryInterceptor(identity))
	if _, err := gw.Complete(t.Context(), req); err != nil {
		t.Fatalf("gateway: %v", err)
	}

	idx := dial(t, serverTLS, client("indexer"), grpc.UnaryInterceptor(identity))
	if _, err := idx.Complete(t.Context(), req); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("indexer: %v, want PermissionDenied", err)
	}

	anon := dial(t, serverTLS, client(""), grpc.UnaryInterceptor(identity))
	if _, err := anon.Complete(t.Context(), req); status.Code(err) != codes.Unavailable {
		t.Fatalf("без сертификата: %v, want Unavailable (рукопожатие не прошло)", err)
	}

	stranger := newPKI(t) // сертификат от чужого центра сертификации
	cfg := client("")
	cfg.Certificates = []tls.Certificate{stranger.issue(t, "gateway", x509.ExtKeyUsageClientAuth)}
	fake := dial(t, serverTLS, cfg, grpc.UnaryInterceptor(identity))
	if _, err := fake.Complete(t.Context(), req); status.Code(err) != codes.Unavailable {
		t.Fatalf("чужой CA: %v, want Unavailable", err)
	}
}
