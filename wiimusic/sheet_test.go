package wiimusic

import (
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"os"
	"strconv"
	"strings"
	"testing"
)

// Draws instruments (WIIMUSIC_SHEET=from,to,pose,tute) in a grid, to look at.
func TestSheet(t *testing.T) {
	a := strings.Split(os.Getenv("WIIMUSIC_SHEET"), ",")
	if len(a) != 5 {
		t.Skip("WIIMUSIC_SHEET not set")
	}
	n := func(i int) int { v, _ := strconv.Atoi(a[i]); return v }
	dataDir = os.Getenv("WIIMUSIC_DATA")
	l, err := loadLibrary()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(os.Getenv("WIIMUSIC_CLIPS") + "/C1.eml.yaz")
	if b == nil {
		b, _ = os.ReadFile(os.Getenv("WIIMUSIC_CLIPS") + "/C1.yaz")
	}
	d, err := unyaz(b)
	if err != nil {
		t.Fatal(err)
	}
	c, err := parseClip(d)
	if err != nil {
		t.Fatal(err)
	}
	const size, across = 200, 9
	plain := image.NewRGBA(image.Rect(0, 0, 4, 4))
	draw.Draw(plain, plain.Rect, image.NewUniform(color.RGBA{150, 180, 210, 255}), image.Point{}, draw.Src)
	out := image.NewRGBA(image.Rect(0, 0, size*across, size*((n(1)-n(0)+across)/across)))
	for i := n(0); i <= n(1); i++ {
		s := newCanvas(plain, size*2)
		p := c.Parts[i%len(c.Parts)]
		p.Instrument, p.Tute, p.Role = i, n(3) == 1, i%6
		if err := s.player(l, &p, &member{X: -15, Y: 12, Scale: 1.5, Pose: n(2), Yaw: 10}); err != nil {
			t.Error(i, err)
		}
		draw.Draw(out, image.Rect(0, 0, size, size).Add(image.Pt((i-n(0))%across*size, (i-n(0))/across*size)), s.image(size), image.Point{}, draw.Src)
	}
	f, _ := os.Create(a[4])
	defer func() { _ = f.Close() }()
	_ = jpeg.Encode(f, out, nil)
}
