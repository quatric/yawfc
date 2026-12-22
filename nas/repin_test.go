//go:build integration

package nas

import (
	"net/http"
	"testing"
	"wwfc/common"
)

// Another console behind the same address logs in to a local game while the upstream is still answering.
func TestRepinAfterLogin(t *testing.T) {
	const ip, pin = "192.0.2.77", "dns=192.0.2.1"
	defer common.SetClientUpstream(ip, "")

	common.SetClientUpstream(ip, "")
	repinAfterLogin(ip, pin, http.StatusOK)
	if got := common.ClientUpstream(ip); got != pin {
		t.Errorf("after an accepted login: pin %q, want %q", got, pin)
	}

	common.SetClientUpstream(ip, "")
	repinAfterLogin(ip, pin, http.StatusBadGateway)
	repinAfterLogin(ip, "", http.StatusOK)
	if got := common.ClientUpstream(ip); got != "" {
		t.Errorf("after a failed or unpinned login: pin %q, want none", got)
	}
}
