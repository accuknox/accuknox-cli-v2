package ui

import (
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

	original := http.DefaultTransport.(*http.Transport).TLSClientConfig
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
	if http.DefaultTransport.(*http.Transport).TLSClientConfig != original {
		t.Fatal("BOM TLS policy changed the global transport")
	}
}
