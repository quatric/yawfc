package nas

import "testing"

// Boom Blox asks for svc 9000 through DWC_SVL, which needs servicetoken and svchost in the reply.
func TestSvclocDls1HasServiceToken(t *testing.T) {
	p := svcloc("", map[string][]byte{"svc": []byte("9000"), "gamecd": []byte("RYBE")})
	if p["servicetoken"] == "" || p["token"] == "" || p["svchost"] == "" {
		t.Fatalf("incomplete svcloc reply: %v", p)
	}
}
