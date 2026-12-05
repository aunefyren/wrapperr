package utilities

import (
	"crypto/tls"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestParseTrustedProxies(t *testing.T) {
	proxies, err := ParseTrustedProxies(" 10.0.0.1, 172.16.0.0/12 ,,2001:db8::/32,::1 ")
	if err != nil {
		t.Fatalf("valid list rejected: %v", err)
	}
	want := []string{"10.0.0.1", "172.16.0.0/12", "2001:db8::/32", "::1"}
	if len(proxies) != len(want) {
		t.Fatalf("got %v, want %v", proxies, want)
	}
	for i := range want {
		if proxies[i] != want[i] {
			t.Fatalf("got %v, want %v", proxies, want)
		}
	}

	if proxies, err := ParseTrustedProxies(""); err != nil || len(proxies) != 0 {
		t.Fatalf("empty value: got %v, %v", proxies, err)
	}

	for _, bad := range []string{"proxy.local", "10.0.0.256", "10.0.0.0/33", "10.0.0.1, nope"} {
		if _, err := ParseTrustedProxies(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestRequestIsHTTPS(t *testing.T) {
	t.Cleanup(func() { SetTrustedProxies(nil) })
	SetTrustedProxies([]string{"10.0.0.0/8"})

	tests := []struct {
		name       string
		remoteAddr string
		proto      string
		tls        bool
		want       bool
	}{
		{"direct TLS", "192.0.2.1:5000", "", true, true},
		{"plain HTTP", "192.0.2.1:5000", "", false, false},
		{"header from untrusted peer", "192.0.2.1:5000", "https", false, false},
		{"header from trusted proxy", "10.1.2.3:5000", "https", false, true},
		{"trusted proxy says http", "10.1.2.3:5000", "http", false, false},
		{"first of several values", "10.1.2.3:5000", "HTTPS, http", false, true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context, _ := gin.CreateTestContext(httptest.NewRecorder())
			context.Request = httptest.NewRequest("GET", "/", nil)
			context.Request.RemoteAddr = test.remoteAddr
			if test.proto != "" {
				context.Request.Header.Set("X-Forwarded-Proto", test.proto)
			}
			if test.tls {
				context.Request.TLS = &tls.ConnectionState{}
			}
			if got := RequestIsHTTPS(context); got != test.want {
				t.Errorf("RequestIsHTTPS = %t, want %t", got, test.want)
			}
		})
	}
}
