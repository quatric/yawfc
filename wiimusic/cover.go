package wiimusic

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"golang.org/x/image/draw"
)

const (
	bareHands = 24  // the jaw harp: small, and low enough to stay out of a portrait
	coverSize = 275 // the size of the game's own jacket pictures, so the band is no sharper than what it stands on
	// The cover shows 30 by 30 of the game's units, from this corner.
	coverUnits = 30
	coverLeft  = -30
	coverFoot  = -4
	headScale  = .078 // from the head models' size to the bodies'
)

// dataDir holds the game's own sounds, scores and pictures, made by tools/build_data.py. It sits beside wwfc.
var dataDir = "wiimusic-data"

var miiServer = "https://mii-unsecure.ariankordi.net/miis/image"

var (
	webClient = &http.Client{Timeout: 30 * time.Second}
	miiGate   = make(chan struct{}, 2)
	coverLock sync.Mutex
)

// miiFile asks the Mii renderer for a picture (png) or a 3D head (glb), keeping every answer on disk. Only cleaned Mii data
// is sent.
func miiFile(mii []byte, kind string, q url.Values) ([]byte, error) {
	if len(mii) != 74 {
		return nil, errors.New("no Mii data")
	}
	q.Set("data", hex.EncodeToString(mii))
	q.Set("shaderType", "wiiu")
	sum := sha256.Sum256([]byte(q.Encode()))
	file := filepath.Join(dataDir, "cache", "mii-"+hex.EncodeToString(sum[:12])+"."+kind)
	if b, err := os.ReadFile(file); err == nil {
		return b, nil
	}
	miiGate <- struct{}{}
	defer func() { <-miiGate }()
	r, err := webClient.Get(miiServer + "." + kind + "?" + q.Encode())
	if err != nil {
		return nil, errors.New("the Mii renderer is unreachable")
	}
	defer func() { _ = r.Body.Close() }()
	b, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if r.StatusCode != http.StatusOK || !bytes.HasPrefix(b, []byte(map[string]string{"png": "\x89PNG", "glb": "glTF"}[kind])) {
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

// tuteModels is the model each part's Tute uses, in the order the game lists them (0x80593A60).
var tuteModels = [6]int{1, 0, 5, 3, 4, 2}

// face returns a player's portrait: the Mii renderer's for a Mii, the game's own model for a Tute.
func (p *part) face() ([]byte, error) {
	if !p.Tute {
		return miiFile(p.mii, "png", url.Values{"type": {"face"}, "width": {"270"}})
	}
	n := tuteModels[p.Role]
	file := filepath.Join(dataDir, "cache", fmt.Sprintf("tute-%d.png", n))
	if b, err := os.ReadFile(file); err == nil {
		return b, nil
	}
	l, err := loadLibrary()
	if err != nil {
		return nil, err
	}
	const size = 270
	c := newCanvas(nil, size*3)
	who := part{Role: p.Role, Tute: true, Instrument: bareHands}
	if err := c.player(l, &who, &member{X: -15, Y: -2, Scale: 3, Pose: 1}); err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := png.Encode(&out, c.image(size)); err != nil {
		return nil, err
	}
	return out.Bytes(), save(file, out.Bytes())
}

func (e *Entry) coverKey() string { return fmt.Sprintf("%d-%s", e.ID, e.hash[:8]) }

// warm draws the pictures a song's page needs before anyone opens it.
func (e *Entry) warm() {
	_, _ = e.cover(e.coverKey())
	for _, p := range e.Parts {
		_, _ = p.face()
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

// coverPoses finds an instrument's pose for the number a clip stores.
var coverPoses = []int{1, 0, 3, 2}

// Joints of the game's bodies, as its instrument table numbers them: 2 to 5 are the hands.
var jointBones = map[int]int{0: 0, 1: 1, 2: 3, 3: 4, 4: 5, 5: 6, 6: 2, 7: 7}

// headJoint turns a Mii head (up is Y, the face looks along Z) to fit a body's head joint (up is X, forward is Y).
var headJoint = mat4{0, headScale, 0, 0, 0, 0, headScale, 0, headScale, 0, 0, 0}

func unit(c [4]float64) *[4]float64 {
	for i := range c {
		c[i] /= 255
	}
	return &c
}

// player draws one member of the band: the body in the cover pose the clip chose, the head, and the instrument.
func (c *canvas) player(l *assets, p *part, m *member) error {
	if p.Instrument < 0 || p.Instrument >= len(l.Instruments) {
		return errors.New("unknown instrument")
	}
	in := &l.Instruments[p.Instrument]
	slot := 2
	if m.Pose >= 0 && m.Pose < len(coverPoses) {
		slot = coverPoses[m.Pose]
	}
	pose := &in.Poses[slot]
	spot := place(float64(m.Scale), vec3{float64(m.Pitch), float64(m.Yaw), float64(m.Tilt)}, vec3{float64(m.X) - coverLeft, float64(m.Y) - coverFoot, float64(m.Z)})
	stand := spot.mul(place(1, vec3{0, in.Turn, 0}, vec3{})).mul(place(1, vec3{}, in.At))
	joints := make([]mat4, len(pose.Joints))
	for i, j := range pose.Joints {
		joints[i] = stand.mul(j)
	}
	at := func(j int) mat4 {
		if b, ok := jointBones[j]; ok {
			return joints[b]
		}
		return stand
	}
	put := func(name string, to mat4, own []mat4, d dress) {
		x := l.Models[name]
		if x == nil {
			return
		}
		if own == nil {
			own = x.Rest
		}
		bones := make([]mat4, len(own))
		for i, b := range own {
			bones[i] = to.mul(b)
		}
		c.draw(l, x, bones, to, d)
	}

	head := at(6)
	if m.Head { // some covers are just faces
		head = spot.mul(place(1, vec3{90, 0, 90}, vec3{0, -2, 0}))
	}
	if p.Tute {
		name := fmt.Sprintf("tute%d-", tuteModels[p.Role])
		if b := l.Models[name+"body"]; b != nil && !m.Head {
			c.draw(l, b, joints, stand, dress{})
		}
		put(name+"head", head, nil, dress{})
		put(name+"face", head, nil, dress{})
	} else {
		glb, err := miiFile(p.mii, "glb", url.Values{"texResolution": {"512"}})
		if err != nil {
			return err
		}
		h, err := parseHead(glb)
		if err != nil {
			return err
		}
		build := p.mii[0x17]
		body := "B_N1"
		if build < 43 {
			body = "B_S1"
		} else if build > 85 {
			body = "B_L1"
		}
		colour := l.Colours[int(p.mii[1]>>1&15)%len(l.Colours)]
		// The band's suit has a skirt on women only, and the cheerleader's on everyone.
		skirt := in.Outfit == "Wear07" || in.Outfit == "Wear00" && p.mii[0]&0x40 != 0
		d := dress{tex: outfitTextures(in.Outfit), c0: unit(colour), skin: &h.skin, bare: !skirt}
		if !m.Head {
			c.draw(l, l.Models[body], joints, stand, d)
		}
		if in.Head != "" { // a costume: no head of its own, the face is painted on
			suit := unit(l.Suits[int(p.mii[1]>>1&15)%len(l.Suits)])
			put(in.Head, head, nil, dress{face: h.face(), dyes: map[string][2]*[4]float64{
				"mt_Head_Dog01": {suit}, "mt_Head_Dog02": {nil, &h.skin}, "mt_Dog_face": {nil, &h.skin}, "mt_cat": {suit}, "mt_cat_face": {nil, &h.skin}}})
		} else {
			c.drawHead(l, h, head.mul(headJoint))
		}
	}
	if m.Head {
		return nil
	}
	for _, x := range in.Parts {
		own := pose.Parts[x.Model]
		put(x.Model, at(x.Joint).mul(place(1, vec3{}, x.Offset)), own, dress{})
	}
	return nil
}

// cover draws a clip's cover: its background, the band where the player put them, and the frame.
func (c *clip) cover(key string) ([]byte, error) {
	file := filepath.Join(dataDir, "cache", "cover"+artVersion+"-"+key+".jpg")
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
	bg, err := readPNG(back)
	if err != nil {
		return nil, err
	}
	l, err := loadLibrary()
	if err != nil {
		return nil, err
	}
	scene, complete := newCanvas(bg, coverSize*3), true
	band := slices.Clone(c.jacket.Members)
	slices.SortStableFunc(band, func(a, b member) int { return cmp.Compare(b.Z, a.Z) }) // the lowest is in front
	for _, m := range band {
		if m.Scale <= 0 || m.Scale > 20 {
			continue
		}
		for j := range c.Parts {
			if c.Parts[j].Role == m.Who {
				scene.clearDepth()
				if scene.player(l, &c.Parts[j], &m) != nil {
					complete = false
				}
			}
		}
	}
	canvas := scene.image(coverSize)
	if fr, err := readPNG(fmt.Sprintf("frame-%d.png", c.jacket.Frame)); err == nil {
		draw.CatmullRom.Scale(canvas, canvas.Bounds(), fr, fr.Bounds(), draw.Over, nil)
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, canvas, &jpeg.Options{Quality: 95}); err != nil {
		return nil, err
	}
	if complete {
		err = save(file, out.Bytes())
	}
	return out.Bytes(), err
}
