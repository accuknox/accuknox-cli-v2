package ui

import (
	"crypto/tls"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestBOMClientTLSVerification(t *testing.T) {
	upstream := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	upstream.Config.ErrorLog = log.New(io.Discard, "", 0)
	upstream.StartTLS()
	defer upstream.Close()

	for _, insecure := range []bool{false, true} {
		name := "verified"
		if insecure {
			name = "insecure"
		}
		t.Run(name, func(t *testing.T) {
			s := NewServer("localhost:0", "test", insecure)
			defer s.bomTransport.CloseIdleConnections()
			resp, err := s.bomClient(time.Second).Get(upstream.URL)
			if resp != nil {
				defer resp.Body.Close()
			}
			if insecure {
				if err != nil {
					t.Fatalf("explicit insecure mode failed: %v", err)
				}
				if resp.StatusCode != http.StatusNoContent {
					t.Fatalf("unexpected status: %d", resp.StatusCode)
				}
			} else if err == nil {
				t.Fatal("default mode accepted an untrusted certificate")
			}
		})
	}

	client := &http.Client{Timeout: time.Second}
	resp, err := client.Get(upstream.URL)
	if resp != nil {
		defer resp.Body.Close()
	}
	var certErr *tls.CertificateVerificationError
	if !errors.As(err, &certErr) {
		t.Fatalf("global transport must still reject an untrusted certificate; got %v", err)
	}
}
