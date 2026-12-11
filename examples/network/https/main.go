// HTTPS-сервер двумя способами.
//
// Локально (по умолчанию): сертификат для localhost генерируется при старте,
// браузер предупредит, что он самоподписанный.
//
//	go run ./examples/network/https
//	curl -k https://localhost:8443          # -k: не проверять самоподписанный сертификат
//
// На сервере с доменом: бесплатный сертификат Let's Encrypt получается и
// продлевается автоматически (нужны открытые порты 80 и 443 и DNS-запись на сервер).
//
//	DOMAIN=example.com ./https
package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"fmt"
	"log"
	"math/big"
	"net"
	"net/http"
	"os"
	"time"

	"golang.org/x/crypto/acme/autocert"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		// HSTS: браузер запомнит, что на этот домен ходить только по HTTPS.
		w.Header().Set("Strict-Transport-Security", "max-age=31536000")
		fmt.Fprintf(w, "Протокол: %s\nTLS: %s\nШифр: %s\n",
			r.Proto, tls.VersionName(r.TLS.Version), tls.CipherSuiteName(r.TLS.CipherSuite))
	})

	tlsConfig := &tls.Config{MinVersion: tls.VersionTLS12} // TLS 1.0 и 1.1 устарели
	httpAddr, httpsAddr := ":8082", ":8443"
	var httpHandler http.Handler = redirectToHTTPS(httpsAddr)

	if domain := os.Getenv("DOMAIN"); domain != "" {
		m := &autocert.Manager{
			Prompt:     autocert.AcceptTOS,
			HostPolicy: autocert.HostWhitelist(domain, "www."+domain), // только свои домены
			Cache:      autocert.DirCache("certs"),                    // сертификаты переживают перезапуск
		}
		tlsConfig = m.TLSConfig() // GetCertificate + протоколы h2, http/1.1 и acme-tls/1
		tlsConfig.MinVersion = tls.VersionTLS12
		httpAddr, httpsAddr = ":80", ":443"
		// На :80 — проверка ACME (http-01) и редирект всего остального на HTTPS.
		httpHandler = m.HTTPHandler(nil)
	} else {
		cert, err := selfSigned("localhost")
		if err != nil {
			log.Fatal(err)
		}
		tlsConfig.Certificates = []tls.Certificate{cert}
	}

	go func() {
		log.Printf("HTTP (редирект) на %s", httpAddr)
		srv := &http.Server{Addr: httpAddr, Handler: httpHandler, ReadHeaderTimeout: 5 * time.Second}
		log.Fatal(srv.ListenAndServe())
	}()

	srv := &http.Server{
		Addr:              httpsAddr,
		Handler:           mux,
		TLSConfig:         tlsConfig,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("HTTPS на %s — HTTP/2 включается автоматически", httpsAddr)
	log.Fatal(srv.ListenAndServeTLS("", "")) // пустые пути: сертификаты уже в TLSConfig
}

func redirectToHTTPS(httpsAddr string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			host = r.Host
		}
		http.Redirect(w, r, "https://"+host+httpsAddr+r.URL.RequestURI(), http.StatusMovedPermanently)
	}
}

// selfSigned создаёт самоподписанный сертификат на год. Только для разработки!
func selfSigned(host string) (tls.Certificate, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, err
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()),
		Subject:      pkix.Name{Organization: []string{"Go course dev"}},
		DNSNames:     []string{host},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return tls.Certificate{}, err
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, nil
}
