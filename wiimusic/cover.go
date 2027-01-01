package wiimusic

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"

	"golang.org/x/image/draw"
	"golang.org/x/image/math/f64"
)

const (
	coverSize = 550
	// The cover is 27.5 units across with its left edge at -27.5, and a Mii at scale 1 stands about 5 units tall.
	coverUnits = 27.5
	miiUnits   = 5.0
)

// dataDir holds the game's own sounds, scores and pictures, made by tools/build_data.py. It sits beside wwfc.
var dataDir = "wiimusic-data"

var miiServer = "https://mii-unsecure.ariankordi.net/miis/image.png"

var (
	webClient = &http.Client{Timeout: 30 * time.Second}
	miiGate   = make(chan struct{}, 2)
	coverLock sync.Mutex
)

// miiPicture renders a Mii in the Wii U style, keeping every picture on disk. Only cleaned Mii data is sent.
func miiPicture(mii []byte, q url.Values) ([]byte, error) {
	if len(mii) != 74 {
		return nil, errors.New("no Mii data")
	}
	q.Set("data", hex.EncodeToString(mii))
	q.Set("shaderType", "wiiu")
	sum := sha256.Sum256([]byte(q.Encode()))
	file := filepath.Join(dataDir, "cache", "mii-"+hex.EncodeToString(sum[:12])+".png")
	if b, err := os.ReadFile(file); err == nil {
		return b, nil
	}
	miiGate <- struct{}{}
	defer func() { <-miiGate }()
	r, err := webClient.Get(miiServer + "?" + q.Encode())
	if err != nil {
		return nil, errors.New("the Mii renderer is unreachable")
	}
	defer func() { _ = r.Body.Close() }()
	b, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if r.StatusCode != http.StatusOK || !bytes.HasPrefix(b, []byte("\x89PNG")) {
		return nil, fmt.Errorf("the Mii renderer answered %s", r.Status)
	}
	return b, save(file, b)
}

func save(file string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(file+".tmp", b, 0o644); err != nil {
		return err
	}
	return os.Rename(file+".tmp", file)
}

func faceOf(mii []byte) ([]byte, error) {
	return miiPicture(mii, url.Values{"type": {"face"}, "width": {"270"}})
}

func (e *Entry) coverKey() string { return fmt.Sprintf("%d-%s", e.ID, e.hash[:8]) }

// warm draws the pictures a song's page needs before anyone opens it.
func (e *Entry) warm() {
	_, _ = e.cover(e.coverKey())
	for _, p := range e.Parts {
		_, _ = faceOf(p.mii)
	}
}

func readPNG(name string) (image.Image, error) {
	f, err := os.Open(filepath.Join(dataDir, "covers", name))
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return png.Decode(f)
}

// solid returns the smallest box around everything that isn't see-through.
func solid(im image.Image) image.Rectangle {
	b, out := im.Bounds(), image.Rectangle{}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a := im.At(x, y).RGBA(); a > 0x1000 {
				out = out.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return out
}

var faces = []string{"normal", "smile_open_mouth", "wink_left", "smile", "surprise", "blink"}

// cover draws a clip's cover: its background, the band where the player put them, and the frame.
func (c *clip) cover(key string) ([]byte, error) {
	file := filepath.Join(dataDir, "cache", "cover-"+key+".jpg")
	if b, err := os.ReadFile(file); err == nil {
		return b, nil
	}
	coverLock.Lock()
	defer coverLock.Unlock()
	if b, err := os.ReadFile(file); err == nil {
		return b, nil
	}
	back := fmt.Sprintf("template-%d.png", c.jacket.Background-2)
	if c.jacket.Background < 2 {
		back = fmt.Sprintf("stage-%d.png", c.jacket.stageArt+10*c.jacket.Background)
	}
	canvas := image.NewRGBA(image.Rect(0, 0, coverSize, coverSize))
	bg, err := readPNG(back)
	if err != nil {
		return nil, err
	}
	draw.CatmullRom.Scale(canvas, canvas.Bounds(), bg, bg.Bounds(), draw.Src, nil)

	const unit = coverSize / coverUnits
	complete := true
	for i := len(c.jacket.Members) - 1; i >= 0; i-- { // the first is in front
		m := c.jacket.Members[i]
		var mii []byte
		for _, p := range c.Parts {
			if p.Role == m.Who {
				mii = p.mii
			}
		}
		if mii == nil || m.Scale <= 0 || m.Scale > 20 {
			continue
		}
		turn := (int(math.Round(float64(m.Yaw)))%360 + 360) % 360
		b, err := miiPicture(mii, url.Values{"type": {"all_body_sugar"}, "bodyType": {"wii"}, "width": {"512"},
			"characterYRotate": {fmt.Sprint(turn)}, "expression": {faces[max(0, m.Pose)%len(faces)]}})
		if err != nil {
			complete = false
			continue
		}
		im, err := png.Decode(bytes.NewReader(b))
		if err != nil {
			complete = false
			continue
		}
		box := solid(im)
		if box.Empty() {
			continue
		}
		// Stand the Mii's feet on its spot, then tilt it about them.
		s := miiUnits * float64(m.Scale) * unit / float64(box.Dy())
		sin, cos := math.Sincos(-float64(m.Tilt) * math.Pi / 180)
		fx, fy := float64(box.Min.X+box.Max.X)/2, float64(box.Max.Y)
		x, y := (float64(m.X)+coverUnits)*unit, coverSize-float64(m.Y)*unit
		draw.CatmullRom.Transform(canvas, f64.Aff3{s * cos, -s * sin, x - s*(cos*fx-sin*fy), s * sin, s * cos, y - s*(sin*fx+cos*fy)}, im, box, draw.Over, nil)
	}
	if fr, err := readPNG(fmt.Sprintf("frame-%d.png", c.jacket.Frame)); err == nil {
		draw.CatmullRom.Scale(canvas, canvas.Bounds(), fr, fr.Bounds(), draw.Over, nil)
	}
	var out bytes.Buffer
	flat := image.NewRGBA(canvas.Bounds())
	draw.Draw(flat, flat.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(flat, flat.Bounds(), canvas, image.Point{}, draw.Over)
	if err := jpeg.Encode(&out, flat, &jpeg.Options{Quality: 90}); err != nil {
		return nil, err
	}
	if complete {
		err = save(file, out.Bytes())
	}
	return out.Bytes(), err
}
