package chat

import (
	"testing"

	bizfile "github.com/jiangbyte/light-gozero/service/portal/api/internal/model/biz/file"
)

func TestRetrieveQuerySkipsWeakVisual(t *testing.T) {
	img := []bizfile.BizFile{{OriginalName: "a.png"}}
	if _, ok := retrieveQuery("这是什么", img); ok {
		t.Fatal("visual probe should skip")
	}
	if _, ok := retrieveQuery("", img); ok {
		t.Fatal("empty+image should skip")
	}
	if q, ok := retrieveQuery("一次性补正资料怎么操作", img); !ok || q == "" {
		t.Fatal("substantive+image should retrieve")
	}
	if _, ok := retrieveQuery("", nil); ok {
		t.Fatal("empty without files should skip")
	}
	if q, ok := retrieveQuery("面上项目申报指南", nil); !ok || q != "面上项目申报指南" {
		t.Fatalf("text-only: %v %q", ok, q)
	}
}
