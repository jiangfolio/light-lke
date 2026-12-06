package response

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIsRequestParseError(t *testing.T) {
	if !isRequestParseError(errors.New(`field "page" is not set`)) {
		t.Fatal("want true for missing field")
	}
	if isRequestParseError(errors.New("connection refused")) {
		t.Fatal("want false for unrelated error")
	}
}

func TestNotFoundHandlerUnifiedBody(t *testing.T) {
	// 1. 模拟未匹配路由，断言 JSON 包络与业务码
	req := httptest.NewRequest(http.MethodGet, "/not-exist", nil)
	rec := httptest.NewRecorder()
	NotFoundHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	assertEnvelopeKeys(t, rec.Body.Bytes())
	var body Body
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if body.Code != codeNotFound || body.Message != msgNotFound {
		t.Fatalf("body = %+v", body)
	}
}

func TestNotAllowedHandlerUnifiedBody(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/any", nil)
	rec := httptest.NewRecorder()
	NotAllowedHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
	assertEnvelopeKeys(t, rec.Body.Bytes())
	var body Body
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if body.Code != codeNotAllowed || body.Message != msgNotAllowed {
		t.Fatalf("body = %+v", body)
	}
}

func TestBodyAlwaysIncludesData(t *testing.T) {
	// 1. 错误体无业务数据时，data 仍序列化为 null，三字段常驻
	raw, err := json.Marshal(Body{Code: 401, Message: "未登录或登录已失效", Data: nil})
	if err != nil {
		t.Fatal(err)
	}
	assertEnvelopeKeys(t, raw)
	if string(raw) != `{"code":401,"message":"未登录或登录已失效","data":null}` {
		t.Fatalf("got %s", raw)
	}
}

// assertEnvelopeKeys 校验原始 JSON 同时含 code/message/data 键。
func assertEnvelopeKeys(t *testing.T, raw []byte) {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("unmarshal map: %v body=%s", err, raw)
	}
	for _, k := range []string{"code", "message", "data"} {
		if _, ok := m[k]; !ok {
			t.Fatalf("missing key %q in %s", k, raw)
		}
	}
}
