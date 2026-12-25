package geoip_test

import (
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/komari-monitor/komari/utils/geoip"
)

type rewriteHostTransport struct {
	target *url.URL
	base   http.RoundTripper
}

func (rt rewriteHostTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	cloned := req.Clone(req.Context())
	cloned.URL.Scheme = rt.target.Scheme
	cloned.URL.Host = rt.target.Host
	cloned.Host = req.URL.Host
	return rt.base.RoundTrip(cloned)
}

func newStubGeoHTTPClient(t *testing.T, handler http.HandlerFunc) *http.Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	target, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatalf("parse stub server URL: %v", err)
	}
	base := srv.Client().Transport
	if base == nil {
		base = http.DefaultTransport
	}
	return &http.Client{
		Timeout:   5 * time.Second,
		Transport: rewriteHostTransport{target: target, base: base},
	}
}

func setCurrentProvider(t *testing.T, provider geoip.GeoIPService) {
	t.Helper()
	prev := geoip.CurrentProvider
	geoip.CurrentProvider = provider
	t.Cleanup(func() {
		geoip.CurrentProvider = prev
	})
}

// 测试GeoIP数据库的初始化和更新功能
func TestMmdb(t *testing.T) {
	svc, err := geoip.NewMaxMindGeoIPService()
	if err != nil {
		t.Fatalf("NewMaxMindGeoIPService failed: %v", err)
	}
	setCurrentProvider(t, svc)
	testIpAddr(t)
}

func TestIpApi(t *testing.T) {
	svc, err := geoip.NewIPAPIService()
	if err != nil {
		t.Fatalf("NewIPAPIService failed: %v", err)
	}
	svc.Client = newStubGeoHTTPClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "ip-api.com" {
			t.Errorf("unexpected host %q, want ip-api.com", r.Host)
		}
		if r.URL.Query().Get("fields") != "status,message,country,countryCode" {
			t.Errorf("unexpected fields query %q", r.URL.Query().Get("fields"))
		}
		if !strings.HasPrefix(r.URL.Path, "/json/") {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","country":"United States","countryCode":"US"}`))
	})
	setCurrentProvider(t, svc)
	testIpAddr(t)
}

func TestGeojs(t *testing.T) {
	svc, err := geoip.NewGeoJSService()
	if err != nil {
		t.Fatalf("NewGeoJSService failed: %v", err)
	}
	svc.Client = newStubGeoHTTPClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "get.geojs.io" {
			t.Errorf("unexpected host %q, want get.geojs.io", r.Host)
		}
		if !strings.HasPrefix(r.URL.Path, "/v1/ip/geo/") || !strings.HasSuffix(r.URL.Path, ".json") {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"country":"United States","country_code":"US"}`))
	})
	setCurrentProvider(t, svc)
	testIpAddr(t)
}

func TestIpInfo(t *testing.T) {
	svc, err := geoip.NewIPInfoService()
	if err != nil {
		t.Fatalf("NewIPInfoService failed: %v", err)
	}
	svc.Client = newStubGeoHTTPClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "ipinfo.io" {
			t.Errorf("unexpected host %q, want ipinfo.io", r.Host)
		}
		if !strings.HasSuffix(r.URL.Path, "/json") {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ip":"8.8.8.8","country":"US"}`))
	})
	setCurrentProvider(t, svc)
	testIpAddr(t)
}

func testIpAddr(t *testing.T) {
	// IPv4
	ipaddr := "8.8.8.8"
	ip := net.ParseIP(ipaddr)
	record, err := geoip.GetGeoInfo(ip)
	if err != nil {
		t.Fatalf("Failed to get GeoIP info for IP %s: %v", ipaddr, err)
	}
	if record == nil {
		t.Fatalf("GeoIP record is nil for IP %s", ipaddr)
	}
	if record.ISOCode == "" && record.Name == "" {
		t.Errorf("Country information is missing for IP %s", ipaddr)
	}
	t.Logf("IPv4:[%s]%s - %s", ipaddr, record.ISOCode, record.Name)

	// IPv6
	ipaddr = "2001:4860:4860::8888"
	ip = net.ParseIP(ipaddr)
	record, err = geoip.GetGeoInfo(ip)
	if err != nil {
		t.Fatalf("Failed to get GeoIP info for IPv6 %s: %v", ipaddr, err)
	}
	if record == nil {
		t.Fatalf("GeoIP record is nil for IPv6 %s", ipaddr)
	}
	if record.ISOCode == "" && record.Name == "" {
		t.Errorf("Country information is missing for IPv6 %s", ipaddr)
	}
	t.Logf("IPv6:[%s]%s - %s", ipaddr, record.ISOCode, record.Name)
}

func TestUnicodeEmoji(t *testing.T) {
	ISOCode := "CN"
	emoji := geoip.GetRegionUnicodeEmoji(ISOCode)
	if emoji != "🇨🇳" {
		t.Errorf("Expected emoji for %s, got %s", ISOCode, emoji)
	}
	t.Logf("Emoji for %s: %s", ISOCode, emoji)
}
