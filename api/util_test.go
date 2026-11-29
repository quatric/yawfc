package api

import "testing"

func TestAuthenticate(t *testing.T) {
	defer func(old string) { apiSecret = old }(apiSecret)
	cases := []struct {
		secret, given string
		want          bool
	}{
		{"", "", false},
		{exampleAPISecret, exampleAPISecret, false},
		{"s3cret-value", "s3cret-value", true},
		{"s3cret-value", "wrong", false},
		{"s3cret-value", "", false},
	}
	for _, c := range cases {
		apiSecret = c.secret
		if got := authenticate(AuthInfo{Secret: c.given}, RoleModerator); got != c.want {
			t.Errorf("secret=%q given=%q: got %v want %v", c.secret, c.given, got, c.want)
		}
	}
	if !authenticate(AuthInfo{}, RoleNone) {
		t.Error("RoleNone must always pass")
	}
}
