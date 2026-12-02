package sake

import "testing"

func TestDefaultBandBrosInfo(t *testing.T) {
	r := defaultBandBrosInfo(1443, 5, "serialid = -294967296")
	if r.Fields["serialid"].Value != "-294967296" || r.Fields["stat"].Value != "1" || r.TableId != "bbdx_info" {
		t.Fatalf("%+v", r)
	}
	if !isBandBros("bandbrosEUds") || isBandBros("mariokartwii") {
		t.Fatal("isBandBros")
	}
}

func TestBandBrosSongName(t *testing.T) {
	for _, n := range []string{"S0437070499.bin", "S0437070499_PR.bin"} {
		if !bandBrosSongRe.MatchString(n) {
			t.Fatal(n)
		}
	}
	if bandBrosSongRe.MatchString("../S0437070499.bin") || bandBrosSongRe.MatchString("S1.bin") {
		t.Fatal("matched a bad name")
	}
}
