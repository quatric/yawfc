package serverbrowser

import "testing"

func TestPrivateFields(t *testing.T) {
	for _, f := range []string{"publicip", "publicport", "localip0", "localip1", "localport", "+gppublicip"} {
		if !isPrivateField(f) {
			t.Errorf("%s should be private", f)
		}
	}
	for _, f := range []string{"gamename", "numplayers", "dwc_pid"} {
		if isPrivateField(f) {
			t.Errorf("%s should be public", f)
		}
	}
	v := publicView(map[string]string{"publicip": "1", "+gppublicip": "2", "gamename": "x"})
	if len(v) != 1 || v["gamename"] != "x" {
		t.Errorf("unexpected view %v", v)
	}
}
