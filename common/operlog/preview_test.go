package operlog

import "testing"

func TestSplitModuleAction(t *testing.T) {
	cases := []struct {
		path       string
		wantModule string
		wantAction string
	}{
		{"/api/v1/user/page", "user", "page"},
		{"/api/v1/auth/password/change", "auth", "password/change"},
		{"/api/v1/auth/email/bind/confirm", "auth", "email/bind/confirm"},
		{"user/page", "user", "page"},
		{"/notice", "notice", "notice"},
		{"", "", ""},
	}
	for _, c := range cases {
		m, a := SplitModuleAction(c.path)
		if m != c.wantModule || a != c.wantAction {
			t.Fatalf("%q => (%q,%q), want (%q,%q)", c.path, m, a, c.wantModule, c.wantAction)
		}
	}
}
