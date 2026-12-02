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
