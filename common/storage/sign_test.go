package storage

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestSignAndVerifyLocalURL(t *testing.T) {
	secret := "unit-test-secret"
	path := JoinAPIPrefix("/api/v1", "/file/upload/part")
	q := url.Values{}
	q.Set("key", "sys/a.txt")
	q.Set("upload_id", "u1")
	q.Set("part_number", "1")
	expireAt := time.Now().UTC().Add(time.Minute)
	signed, err := SignLocalURL(secret, http.MethodPut, path, q, expireAt)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(signed, "sig=") || !strings.Contains(signed, "exp=") {
		t.Fatalf("signed=%s", signed)
	}
	u, err := url.Parse(signed)
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyLocalURL(secret, http.MethodPut, u.Path, u.Query(), time.Now()); err != nil {
		t.Fatalf("verify: %v", err)
	}
	if err := VerifyLocalURL(secret, http.MethodGet, u.Path, u.Query(), time.Now()); err == nil {
		t.Fatal("want method mismatch")
	}
	bad := cloneValues(u.Query())
	bad.Set("sig", "00")
	if err := VerifyLocalURL(secret, http.MethodPut, u.Path, bad, time.Now()); err == nil {
		t.Fatal("want bad sig")
	}
	expired := cloneValues(u.Query())
	if err := VerifyLocalURL(secret, http.MethodPut, u.Path, expired, expireAt.Add(2*time.Minute)); err == nil {
		t.Fatal("want expired")
	}
}

func TestJoinAPIPrefix(t *testing.T) {
	if got := JoinAPIPrefix("/api/v1", "/file/download"); got != "/api/v1/file/download" {
		t.Fatalf("got %s", got)
	}
	if got := JoinAPIPrefix("api/v1/", "file/download"); got != "/api/v1/file/download" {
		t.Fatalf("got %s", got)
	}
}
