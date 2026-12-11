package geoip

import (
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMaxMindUpdateDatabaseErrorDoesNotDeadlock(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "upstream error", http.StatusInternalServerError)
	}))
	defer srv.Close()

	origURL := GeoIpUrl
	GeoIpUrl = srv.URL
	t.Cleanup(func() {
		GeoIpUrl = origURL
	})

	svc := &MaxMindGeoIPService{
		dbFilePath: filepath.Join(t.TempDir(), "GeoLite2-Country.mmdb"),
	}

	if err := svc.UpdateDatabase(); err == nil {
		t.Fatal("expected UpdateDatabase to fail on HTTP 500")
	}

	done := make(chan struct{})
	go func() {
		_, _ = svc.GetGeoInfo(net.ParseIP("8.8.8.8"))
		_ = svc.Close()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("MaxMindGeoIPService mutex remained locked after UpdateDatabase error")
	}
}

func TestMaxMindUpdateDatabaseInvalidPayloadKeepsExistingFile(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("not-a-valid-mmdb"))
	}))
	defer srv.Close()

	origURL := GeoIpUrl
	GeoIpUrl = srv.URL
	t.Cleanup(func() {
		GeoIpUrl = origURL
	})

	dir := t.TempDir()
	dbPath := filepath.Join(dir, "GeoLite2-Country.mmdb")
	const sentinel = "existing-sentinel"
	if err := os.WriteFile(dbPath, []byte(sentinel), 0644); err != nil {
		t.Fatalf("write sentinel file: %v", err)
	}

	svc := &MaxMindGeoIPService{dbFilePath: dbPath}
	if err := svc.UpdateDatabase(); err == nil {
		t.Fatal("expected UpdateDatabase to reject invalid mmdb payload")
	}

	got, err := os.ReadFile(dbPath)
	if err != nil {
		t.Fatalf("read sentinel file: %v", err)
	}
	if string(got) != sentinel {
		t.Fatalf("existing database file was modified: got %q, want %q", string(got), sentinel)
	}

	matches, err := filepath.Glob(filepath.Join(dir, "*.mmdb.tmp"))
	if err != nil {
		t.Fatalf("glob temp files: %v", err)
	}
	if len(matches) != 0 {
		t.Fatalf("unexpected leftover temp files: %v", matches)
	}

	done := make(chan struct{})
	go func() {
		_ = svc.Close()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("MaxMindGeoIPService mutex remained locked after invalid payload")
	}
}
