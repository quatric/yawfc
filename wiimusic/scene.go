package wiimusic

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// The cover scene: the game's own models, poses and materials (models.json.gz, made by tools/build_models.py), drawn in
// software. Materials run through the same TEV stages the console's graphics chip would use.

type (
	vec3 [3]float64
	mat4 [12]float64 // three rows of four
)

func (a mat4) mul(b mat4) (m mat4) {
	for i := 0; i < 3; i++ {
		for j := 0; j < 4; j++ {
			for k := 0; k < 3; k++ {
				m[i*4+j] += a[i*4+k] * b[k*4+j]
			}
		}
		m[i*4+3] += a[i*4+3]
	}
	return m
}

func (a mat4) point(v vec3) vec3 {
	return vec3{a[0]*v[0] + a[1]*v[1] + a[2]*v[2] + a[3], a[4]*v[0] + a[5]*v[1] + a[6]*v[2] + a[7], a[8]*v[0] + a[9]*v[1] + a[10]*v[2] + a[11]}
}

func (a mat4) turn(v vec3) vec3 {
	r := vec3{a[0]*v[0] + a[1]*v[1] + a[2]*v[2], a[4]*v[0] + a[5]*v[1] + a[6]*v[2], a[8]*v[0] + a[9]*v[1] + a[10]*v[2]}
	n := math.Sqrt(r[0]*r[0] + r[1]*r[1] + r[2]*r[2])
	if n == 0 {
		return r
	}
	return vec3{r[0] / n, r[1] / n, r[2] / n}
}

const ambient, lamp = .45, .75

// place builds a matrix from a scale, an X-Y-Z rotation in degrees, and a position.
func place(s float64, r, t vec3) mat4 {
	sx, cx := math.Sincos(r[0] * math.Pi / 180)
	sy, cy := math.Sincos(r[1] * math.Pi / 180)
	sz, cz := math.Sincos(r[2] * math.Pi / 180)
	return mat4{
		s * cy * cz, s * (sx*sy*cz - cx*sz), s * (cx*sy*cz + sx*sz), t[0],
		s * cy * sz, s * (sx*sy*sz + cx*cz), s * (cx*sy*sz - sx*cz), t[1],
		-s * sy, s * sx * cy, s * cx * cy, t[2],
	}
}

type vertex struct {
	bone int
	p, n vec3
	c    [4]float64
	uv   [2][2]float64
}

type texture struct {
	w, h int
	pix  []uint8
}

func decodeTexture(b []byte) (*texture, error) {
	im, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	out := image.NewNRGBA(image.Rect(0, 0, im.Bounds().Dx(), im.Bounds().Dy()))
	if src, ok := im.(*image.NRGBA); ok { // keep the colours under see-through pixels: outfits use alpha as a mask
		for y := 0; y < src.Rect.Dy(); y++ {
			copy(out.Pix[y*out.Stride:(y+1)*out.Stride], src.Pix[y*src.Stride:])
		}
	} else {
		draw.Draw(out, out.Rect, im, im.Bounds().Min, draw.Src)
	}
	return &texture{out.Rect.Dx(), out.Rect.Dy(), out.Pix}, nil
}

func wrapCoord(i, n, mode int) int {
	switch mode {
	case 1:
		return (i%n + n) % n
	case 2:
		i = (i%(2*n) + 2*n) % (2 * n)
		if i >= n {
			i = 2*n - 1 - i
		}
		return i
	}
	return min(max(i, 0), n-1)
}

// sample reads a texture with smoothing, in 0..1.
func (t *texture) sample(u, v float64, wrap [2]int) (c [4]float64) {
	x, y := u*float64(t.w)-.5, v*float64(t.h)-.5
	x0, y0 := math.Floor(x), math.Floor(y)
	fx, fy := x-x0, y-y0
	for k := 0; k < 4; k++ {
		i, j := k&1, k>>1
		w := (1 - fx + float64(i)*(2*fx-1)) * (1 - fy + float64(j)*(2*fy-1))
		if w == 0 {
			continue
		}
		o := 4 * (wrapCoord(int(y0)+j, t.h, wrap[1])*t.w + wrapCoord(int(x0)+i, t.w, wrap[0]))
		for q := range c {
			c[q] += w * float64(t.pix[o+q]) / 255
		}
	}
	return c
}

type (
	tevStage struct {
		tex, coord, ras int // -1: none
		ca, aa          int // the combiner words
		kc, ka          int
	}
	mesh struct {
		Mat struct {
			Name string `json:"name"`
			Tex  []struct {
				Name string `json:"name"`
				Wrap [2]int `json:"wrap"`
			} `json:"tex"`
			Stages int               `json:"stages"`
			Gens   []uint32          `json:"gens"`
			SRT    [][5]float64      `json:"srt"`
			BP     map[string]uint32 `json:"bp"`
			Konst  map[string]uint32 `json:"konst"`
			Regs   map[string]uint32 `json:"regs"`
			Ctrl   [2]uint32         `json:"ctrl"`
			Colour [4]float64        `json:"colour"`
		} `json:"mat"`
		Xlu bool   `json:"xlu"`
		V   string `json:"v"`

		verts  []vertex
		stages []tevStage
		regs   [4][4]float64
		konst  [4][4]float64
		swap   [4][4]int
		test   uint32

		spheres bool // lit by the lm_0 and lm_1 pictures
	}
	model struct {
		Meshes []*mesh `json:"meshes"`
		Rest   []mat4  `json:"rest"`
	}
	assets struct {
		Models      map[string]*model `json:"models"`
		Instruments []struct {
			Outfit string  `json:"outfit"`
			Turn   float64 `json:"turn"`
			At     vec3    `json:"at"`
			Head   string  `json:"head"`
			Parts  []struct {
				Model  string `json:"model"`
				Joint  int    `json:"joint"`
				Offset vec3   `json:"offset"`
			} `json:"parts"`
			Poses []struct {
				Joints []mat4            `json:"joints"`
				Parts  map[string][]mat4 `json:"parts"`
			} `json:"poses"`
		} `json:"instruments"`
		Colours  [][4]float64      `json:"colours"`
		Suits    [][4]float64      `json:"suits"` // the animal costumes, by favourite colour
		Textures map[string]string `json:"textures"`

		sync.Mutex
		tex map[string]*texture
	}
)

var loadLibrary = sync.OnceValues(func() (*assets, error) {
	f, err := os.Open(filepath.Join(dataDir, "models.json.gz"))
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	z, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	l := &assets{tex: map[string]*texture{}}
	if err := json.NewDecoder(z).Decode(l); err != nil {
		return nil, err
	}
	for _, m := range l.Models {
		for _, x := range m.Meshes {
			if err := x.prepare(); err != nil {
				return nil, err
			}
		}
	}
	return l, nil
})

func (l *assets) texture(name string) *texture {
	l.Lock()
	defer l.Unlock()
	if t, ok := l.tex[name]; ok {
		return t
	}
	var t *texture
	if b, err := base64.StdEncoding.DecodeString(l.Textures[name]); err == nil && len(b) > 0 {
		t, _ = decodeTexture(b)
	}
	l.tex[name] = t
	return t
}

func signed11(v uint32) float64 {
	return float64(int32(v&0x7FF)<<21>>21) / 255
}

func (m *mesh) prepare() error {
	raw, err := base64.StdEncoding.DecodeString(m.V)
	if err != nil || len(raw)%46 != 0 {
		return errors.New("bad model data")
	}
	m.V = ""
	f := func(o int) float64 { return float64(math.Float32frombits(binary.LittleEndian.Uint32(raw[o:]))) }
	for o := 0; o < len(raw); o += 46 {
		v := vertex{bone: int(binary.LittleEndian.Uint16(raw[o:])), p: vec3{f(o + 2), f(o + 6), f(o + 10)}, n: vec3{f(o + 14), f(o + 18), f(o + 22)}}
		for i := range v.c {
			v.c[i] = float64(raw[o+26+i]) / 255
		}
		v.uv = [2][2]float64{{f(o + 30), f(o + 34)}, {f(o + 38), f(o + 42)}}
		m.verts = append(m.verts, v)
	}
	bp := func(r int) uint32 { return m.Mat.BP[strconv.Itoa(r)] }
	pick := func(from map[string]uint32, i int) [4]float64 {
		ra, bg := from[strconv.Itoa(0xE0+2*i)], from[strconv.Itoa(0xE1+2*i)]
		return [4]float64{signed11(ra), signed11(bg >> 12), signed11(bg), signed11(ra >> 12)}
	}
	for i := range m.regs {
		m.regs[i], m.konst[i] = pick(m.Mat.Regs, i), pick(m.Mat.Konst, i)
		rg, ba := bp(0xF6+2*i), bp(0xF7+2*i)
		m.swap[i] = [4]int{int(rg & 3), int(rg >> 2 & 3), int(ba & 3), int(ba >> 2 & 3)}
	}
	for i := 0; i < m.Mat.Stages; i++ {
		o, k := bp(0x28+i/2)>>(12*(i&1)), bp(0xF6+i/2)>>(4+10*(i&1))
		s := tevStage{tex: -1, coord: int(o >> 3 & 7), ras: int(o >> 7 & 7), ca: int(bp(0xC0 + 2*i)), aa: int(bp(0xC1 + 2*i)), kc: int(k & 31), ka: int(k >> 5 & 31)}
		if o>>6&1 == 1 {
			s.tex = int(o & 7)
		}
		m.stages = append(m.stages, s)
	}
	m.test = bp(0xF3)
	for _, t := range m.Mat.Tex {
		m.spheres = m.spheres || t.Name == "lm_0"
	}
	return nil
}

// dress holds what the game changes on a material as it runs: textures and the first two colour registers.
type dress struct {
	tex  map[string]string
	c0   *[4]float64
	skin *[4]float64
	bare bool                      // without the skirt some outfits have
	face *texture                  // stands in for a costume's blank face
	dyes map[string][2]*[4]float64 // by material, for costumes: both registers
}

func clamp01(v float64) float64 { return min(max(v, 0), 1) }

func konstant(k [4][4]float64, sel, channel int) float64 {
	switch {
	case sel < 8:
		return float64(8-sel) / 8
	case sel >= 16:
		return k[sel&3][(sel-16)>>2]
	case sel >= 12 && channel < 3:
		return k[sel-12][channel]
	}
	return 0
}

// shade runs one pixel through the material's stages.
func (m *mesh) shade(tex []*texture, regs [4][4]float64, n vec3, clr [4]float64, uv [2][2]float64) ([4]float64, bool) {
	var ras [4]float64
	for i := range ras {
		ctrl, mat := m.Mat.Ctrl[i/3], m.Mat.Colour[i]/255
		if ctrl&1 == 1 {
			mat = clr[i]
		}
		if ctrl&2 == 0 {
			ras[i] = mat
		} else if i == 3 {
			ras[i] = mat
		} else if !m.spheres { // the cover's lamp, up to the left; materials with light spheres don't use it
			ras[i] = mat * clamp01(ambient+lamp*max(0, (n[1]+n[2]-n[0])/math.Sqrt(3)))
		}
	}
	var coords [8][2]float64
	for i, g := range m.Mat.Gens {
		if i > 7 {
			break
		}
		if g>>7&31 == 1 { // by normal: the light spheres and shiny metal
			coords[i] = [2]float64{n[0]*.5 + .5, .5 - n[1]*.5}
			continue
		}
		c := uv[0]
		if g>>7&31 == 6 {
			c = uv[1]
		}
		if i < len(m.Mat.SRT) {
			if s := m.Mat.SRT[i]; s[0] != 0 && s[1] != 0 {
				c = [2]float64{c[0]*s[0] - s[3]*s[0], c[1]*s[1] + s[4]*s[1]}
			}
		}
		coords[i] = c
	}
	for i := range m.stages {
		s := &m.stages[i]
		t := [4]float64{1, 1, 1, 1}
		if s.tex >= 0 && s.tex < len(tex) && tex[s.tex] != nil {
			raw := tex[s.tex].sample(coords[s.coord][0], coords[s.coord][1], m.Mat.Tex[s.tex].Wrap)
			for q, w := range m.swap[s.aa>>2&3] {
				t[q] = raw[w]
			}
		}
		var r [4]float64
		if s.ras == 0 || s.ras == 1 {
			for q, w := range m.swap[s.aa&3] {
				r[q] = ras[w]
			}
		}
		var out [4]float64
		colour := func(sel, ch int) float64 {
			switch sel {
			case 0, 2, 4, 6:
				return regs[sel/2][ch]
			case 1, 3, 5, 7:
				return regs[sel/2][3]
			case 8:
				return t[ch]
			case 9:
				return t[3]
			case 10:
				return r[ch]
			case 11:
				return r[3]
			case 12:
				return 1
			case 13:
				return .5
			case 14:
				return konstant(m.konst, s.kc, ch)
			}
			return 0
		}
		alpha := func(sel int) float64 {
			switch sel {
			case 0, 1, 2, 3:
				return regs[sel][3]
			case 4:
				return t[3]
			case 5:
				return r[3]
			case 6:
				return konstant(m.konst, s.ka, 3)
			}
			return 0
		}
		combine := func(word int, a, b, c, d float64) float64 {
			if word>>16&3 == 3 { // compare
				hit := a > b
				if word>>18&1 == 1 {
					hit = a == b
				}
				if hit {
					d += c
				}
			} else {
				v := clamp01(a)*(1-clamp01(c)) + clamp01(b)*clamp01(c)
				if word>>18&1 == 1 {
					v = -v
				}
				d = (d + v + []float64{0, .5, -.5}[word>>16&3]) * []float64{1, 2, 4, .5}[word>>20&3]
			}
			if word>>19&1 == 1 {
				return clamp01(d)
			}
			return min(max(d, -4), 4)
		}
		for ch := 0; ch < 3; ch++ {
			out[ch] = combine(s.ca, colour(s.ca>>12&15, ch), colour(s.ca>>8&15, ch), colour(s.ca>>4&15, ch), colour(s.ca&15, ch))
		}
		out[3] = combine(s.aa, alpha(s.aa>>13&7), alpha(s.aa>>10&7), alpha(s.aa>>7&7), alpha(s.aa>>4&7))
		copy(regs[s.ca>>22&3][:3], out[:3])
		regs[s.aa>>22&3][3] = out[3]
	}
	a := regs[0][3]
	passes := func(op uint32, ref float64) bool {
		switch op {
		case 0:
			return false
		case 1:
			return a < ref
		case 2:
			return math.Abs(a-ref) < 1./512
		case 3:
			return a <= ref
		case 4:
			return a > ref
		case 5:
			return math.Abs(a-ref) >= 1./512
		case 6:
			return a >= ref
		}
		return true
	}
	p, q := passes(m.test>>16&7, float64(m.test&255)/255), passes(m.test>>19&7, float64(m.test>>8&255)/255)
	ok := [4]bool{p && q, p || q, p != q, p == q}[m.test>>22&3]
	return regs[0], ok
}

// canvas is a picture with depth. Its units are the game's, with the origin at the bottom left.
type canvas struct {
	size  int
	scale float64
	pix   []float32 // red, green, blue
	depth []float32
	clear bool
}

// newCanvas starts a canvas with a picture behind it, or see-through without one.
func newCanvas(back image.Image, size int) *canvas {
	c := &canvas{size: size, scale: float64(size) / coverUnits, pix: make([]float32, size*size*3), depth: make([]float32, size*size), clear: back == nil}
	c.clearDepth()
	if back == nil {
		return c
	}
	b := back.Bounds()
	t := &texture{b.Dx(), b.Dy(), make([]uint8, 4*b.Dx()*b.Dy())}
	draw.Draw(&image.NRGBA{Pix: t.pix, Stride: 4 * t.w, Rect: image.Rect(0, 0, t.w, t.h)}, image.Rect(0, 0, t.w, t.h), back, b.Min, draw.Src)
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			p := t.sample((float64(x)+.5)/float64(size), (float64(y)+.5)/float64(size), [2]int{})
			for q := 0; q < 3; q++ {
				c.pix[(y*size+x)*3+q] = float32(p[q]*p[3] + 1 - p[3])
			}
		}
	}
	return c
}

func (c *canvas) clearDepth() {
	for i := range c.depth {
		c.depth[i] = float32(math.Inf(-1))
	}
}

type corner struct {
	p, n vec3
	c    [4]float64
	uv   [2][2]float64
}

// triangles fills every three corners; shade returns a pixel's colour, or false to leave it out.
func (c *canvas) triangles(v []corner, solid bool, shade func(n vec3, clr [4]float64, uv [2][2]float64) ([4]float64, bool)) {
	for i := range v {
		v[i].p[0] *= c.scale
		v[i].p[1] = float64(c.size) - v[i].p[1]*c.scale
	}
	for i := 0; i+2 < len(v); i += 3 {
		a, b, d := &v[i], &v[i+1], &v[i+2]
		area := (b.p[0]-a.p[0])*(d.p[1]-a.p[1]) - (d.p[0]-a.p[0])*(b.p[1]-a.p[1])
		if math.Abs(area) < 1e-9 {
			continue
		}
		x0, x1 := max(0, int(min(a.p[0], b.p[0], d.p[0]))), min(c.size-1, int(max(a.p[0], b.p[0], d.p[0])))
		y0, y1 := max(0, int(min(a.p[1], b.p[1], d.p[1]))), min(c.size-1, int(max(a.p[1], b.p[1], d.p[1])))
		for y := y0; y <= y1; y++ {
			for x := x0; x <= x1; x++ {
				px, py := float64(x)+.5, float64(y)+.5
				w1 := ((px-a.p[0])*(d.p[1]-a.p[1]) - (d.p[0]-a.p[0])*(py-a.p[1])) / area
				w2 := ((b.p[0]-a.p[0])*(py-a.p[1]) - (px-a.p[0])*(b.p[1]-a.p[1])) / area
				w0 := 1 - w1 - w2
				if w0 < 0 || w1 < 0 || w2 < 0 {
					continue
				}
				o := y*c.size + x
				z := float32(w0*a.p[2] + w1*b.p[2] + w2*d.p[2])
				if z <= c.depth[o] {
					continue
				}
				var n vec3
				var clr [4]float64
				var uv [2][2]float64
				for q := range n {
					n[q] = w0*a.n[q] + w1*b.n[q] + w2*d.n[q]
				}
				if l := math.Sqrt(n[0]*n[0] + n[1]*n[1] + n[2]*n[2]); l > 0 {
					n = vec3{n[0] / l, n[1] / l, n[2] / l}
				}
				for q := range clr {
					clr[q] = w0*a.c[q] + w1*b.c[q] + w2*d.c[q]
				}
				for q := range uv {
					for r := range uv[q] {
						uv[q][r] = w0*a.uv[q][r] + w1*b.uv[q][r] + w2*d.uv[q][r]
					}
				}
				s, ok := shade(n, clr, uv)
				if !ok {
					continue
				}
				al := 1.
				if !solid {
					al = clamp01(s[3])
				}
				if al > .5 {
					c.depth[o] = z
				}
				for q := 0; q < 3; q++ {
					c.pix[o*3+q] = float32(clamp01(s[q])*al + float64(c.pix[o*3+q])*(1-al))
				}
			}
		}
	}
}

// draw puts a model on the canvas, with one matrix for each of its bones and one for points no single bone holds.
func (c *canvas) draw(l *assets, m *model, bones []mat4, whole mat4, d dress) {
	for pass := 0; pass < 2; pass++ {
		for _, x := range m.Meshes {
			if x.Xlu != (pass == 1) || d.bare && x.Mat.Name == "mt_main2" {
				continue
			}
			v := make([]corner, len(x.verts))
			for i, s := range x.verts {
				b := whole
				if s.bone < len(bones) {
					b = bones[s.bone]
				}
				v[i] = corner{b.point(s.p), b.turn(s.n), s.c, s.uv}
			}
			tex := make([]*texture, len(x.Mat.Tex))
			for i, t := range x.Mat.Tex {
				name := t.Name
				if r, ok := d.tex[name]; ok {
					name = r
				}
				if d.face != nil && strings.HasSuffix(name, "/face_dummy") {
					tex[i] = d.face
				} else {
					tex[i] = l.texture(name)
				}
			}
			regs := x.regs
			if d.c0 != nil {
				regs[1] = *d.c0
			}
			if d.skin != nil {
				regs[2] = *d.skin
			}
			for i, c := range d.dyes[x.Mat.Name] {
				if c != nil {
					regs[1+i] = *c
				}
			}
			c.triangles(v, !x.Xlu, func(n vec3, clr [4]float64, uv [2][2]float64) ([4]float64, bool) {
				return x.shade(tex, regs, n, clr, uv)
			})
		}
	}
}

// head is a Mii's head as the Mii renderer's 3D file has it.
type head struct {
	parts      []headPart
	mask, nose int // parts with the face and the line of the nose, or -1
	skin       [4]float64
}

type headPart struct {
	v     []corner
	base  [4]float64
	tex   *texture
	blend bool
}

func parseHead(b []byte) (*head, error) {
	bad := errors.New("bad head model")
	if len(b) < 28 || string(b[:4]) != "glTF" {
		return nil, bad
	}
	n := int(binary.LittleEndian.Uint32(b[12:]))
	if n < 0 || 28+n > len(b) {
		return nil, bad
	}
	bin := b[28+n:]
	var g struct {
		Accessors []struct{ BufferView, ByteOffset, ComponentType, Count int }
		Views     []struct{ ByteOffset, ByteLength, ByteStride int } `json:"bufferViews"`
		Images    []struct{ BufferView int }
		Textures  []struct{ Source int }
		Materials []struct {
			Name      string
			AlphaMode string
			PBR       struct {
				BaseColorFactor  *[4]float64
				BaseColorTexture *struct{ Index int }
			} `json:"pbrMetallicRoughness"`
		}
		Meshes []struct {
			Primitives []struct {
				Attributes map[string]int
				Indices    *int
				Material   int
			}
		}
		Asset struct {
			Extras struct {
				AdditionalInfo struct{ SkinColor [4]float64 }
			}
		}
	}
	if json.Unmarshal(b[20:20+n], &g) != nil {
		return nil, bad
	}
	failed := false
	floats := func(i, width int) [][]float64 {
		if i < 0 || i >= len(g.Accessors) || g.Accessors[i].BufferView >= len(g.Views) {
			failed = true
			return nil
		}
		a := g.Accessors[i]
		v := g.Views[a.BufferView]
		size := map[int]int{5120: 1, 5121: 1, 5122: 2, 5123: 2, 5125: 4, 5126: 4}[a.ComponentType]
		stride := v.ByteStride
		if stride == 0 {
			stride = size * width
		}
		o := v.ByteOffset + a.ByteOffset
		if size == 0 || o < 0 || a.Count < 0 || a.Count > 1<<20 || stride < 0 || stride > 256 || o+a.Count*stride > len(bin)+stride || o+max(0, a.Count-1)*stride+size*width > len(bin) {
			failed = true
			return nil
		}
		out := make([][]float64, a.Count)
		for k := range out {
			out[k] = make([]float64, width)
			for q := range out[k] {
				p := bin[o+k*stride+q*size:]
				switch a.ComponentType {
				case 5126:
					out[k][q] = float64(math.Float32frombits(binary.LittleEndian.Uint32(p)))
				case 5125:
					out[k][q] = float64(binary.LittleEndian.Uint32(p))
				case 5123:
					out[k][q] = float64(binary.LittleEndian.Uint16(p))
				case 5122:
					out[k][q] = float64(int16(binary.LittleEndian.Uint16(p))) / 32767
				case 5121:
					out[k][q] = float64(p[0])
				case 5120:
					out[k][q] = float64(int8(p[0])) / 127
				}
			}
		}
		return out
	}
	h := &head{mask: -1, nose: -1, skin: g.Asset.Extras.AdditionalInfo.SkinColor}
	srgb := func(v float64) float64 {
		if v <= .0031308 {
			return v * 12.92
		}
		return 1.055*math.Pow(v, 1/2.4) - .055
	}
	for _, m := range g.Meshes {
		for _, p := range m.Primitives {
			if p.Material < 0 || p.Material >= len(g.Materials) || p.Indices == nil {
				continue
			}
			pos, nrm := floats(p.Attributes["POSITION"], 3), floats(p.Attributes["NORMAL"], 3)
			var uv [][]float64
			if i, ok := p.Attributes["TEXCOORD_0"]; ok {
				uv = floats(i, 2)
			}
			mat := g.Materials[p.Material]
			part := headPart{base: [4]float64{1, 1, 1, 1}, blend: mat.AlphaMode != "" && mat.AlphaMode != "OPAQUE"}
			if f := mat.PBR.BaseColorFactor; f != nil {
				part.base = [4]float64{srgb(f[0]), srgb(f[1]), srgb(f[2]), f[3]}
			}
			if t := mat.PBR.BaseColorTexture; t != nil && t.Index < len(g.Textures) && g.Textures[t.Index].Source < len(g.Images) {
				v := g.Views[g.Images[g.Textures[t.Index].Source].BufferView]
				if v.ByteOffset+v.ByteLength <= len(bin) {
					part.tex, _ = decodeTexture(bin[v.ByteOffset : v.ByteOffset+v.ByteLength])
				}
			}
			for _, ix := range floats(*p.Indices, 1) {
				i := int(ix[0])
				if i >= len(pos) || i >= len(nrm) {
					return nil, bad
				}
				c := corner{p: vec3(pos[i]), n: vec3(nrm[i])}
				if i < len(uv) {
					c.uv[0] = [2]float64(uv[i])
				}
				part.v = append(part.v, c)
			}
			switch {
			case strings.Contains(mat.Name, "XluMask"):
				h.mask = len(h.parts)
			case strings.Contains(mat.Name, "NoseLine"):
				h.nose = len(h.parts)
			}
			h.parts = append(h.parts, part)
		}
	}
	if failed || len(h.parts) == 0 {
		return nil, bad
	}
	return h, nil
}

// face paints a Mii's eyes, mouth and nose line on one picture, as the game does for the costumes that hide its head.
func (h *head) face() *texture {
	if h.mask < 0 || h.parts[h.mask].tex == nil {
		return nil
	}
	m := &h.parts[h.mask]
	out := &texture{w: m.tex.w, h: m.tex.h, pix: slices.Clone(m.tex.pix)}
	over := func(o int, c [4]float64) {
		for q := 0; q < 3; q++ {
			out.pix[o+q] = uint8(255*clamp01(c[q])*c[3] + float64(out.pix[o+q])*(1-c[3]))
		}
	}
	for o := 0; o < len(out.pix); o += 4 {
		c := [4]float64{float64(out.pix[o]) / 255, float64(out.pix[o+1]) / 255, float64(out.pix[o+2]) / 255, float64(out.pix[o+3]) / 255}
		over(o, [4]float64{h.skin[0], h.skin[1], h.skin[2], 1})
		over(o, c)
		out.pix[o+3] = 255
	}
	if h.nose < 0 || h.parts[h.nose].tex == nil {
		return out
	}
	// The mask lies over the front of the head, so there its picture is a plain scaling of x and y. Fit that scaling.
	fit := func(v []corner, in, to func(corner) float64, use func(corner) bool) (k, c float64) {
		var n, sx, sy, sxx, sxy float64
		for _, p := range v {
			if use(p) {
				x, y := in(p), to(p)
				n, sx, sy, sxx, sxy = n+1, sx+x, sy+y, sxx+x*x, sxy+x*y
			}
		}
		if d := n*sxx - sx*sx; d != 0 {
			k = (n*sxy - sx*sy) / d
			c = (sy - k*sx) / n
		}
		return
	}
	x, y := func(p corner) float64 { return p.p[0] }, func(p corner) float64 { return p.p[1] }
	u, w := func(p corner) float64 { return p.uv[0][0] }, func(p corner) float64 { return p.uv[0][1] }
	front := func(p corner) bool { return p.p[2] > 15 && math.Abs(p.p[0]) < 12 && p.p[1] > 8 && p.p[1] < 42 }
	every := func(corner) bool { return true }
	line := &h.parts[h.nose]
	// From the mask's picture to the head, and from there to the nose line's picture.
	ax, bx := fit(m.v, u, x, front)
	ay, by := fit(m.v, w, y, front)
	au, bu := fit(line.v, x, u, every)
	av, bv := fit(line.v, y, w, every)
	for j := 0; j < out.h; j++ {
		for i := 0; i < out.w; i++ {
			p := [2]float64{au*(ax*(float64(i)+.5)/float64(out.w)+bx) + bu, av*(ay*(float64(j)+.5)/float64(out.h)+by) + bv}
			if p[0] < 0 || p[0] > 1 || p[1] < 0 || p[1] > 1 {
				continue
			}
			s := line.tex.sample(p[0], p[1], [2]int{})
			over((j*out.w+i)*4, [4]float64{s[0] * line.base[0], s[1] * line.base[1], s[2] * line.base[2], s[3] * line.base[3]})
		}
	}
	return out
}

// drawHead lights a Mii's head with the same spheres as the bodies.
func (c *canvas) drawHead(l *assets, h *head, at mat4) {
	l0, l1 := l.texture("lm_0"), l.texture("lm_1")
	for pass := 0; pass < 2; pass++ {
		for _, p := range h.parts {
			if p.blend != (pass == 1) {
				continue
			}
			v := make([]corner, len(p.v))
			for i, s := range p.v {
				v[i] = s
				v[i].p, v[i].n = at.point(s.p), at.turn(s.n)
				if p.blend {
					v[i].p[2] += .02 // faces lie on the skin
				}
			}
			c.triangles(v, !p.blend, func(n vec3, _ [4]float64, uv [2][2]float64) ([4]float64, bool) {
				s := p.base
				if p.tex != nil {
					t := p.tex.sample(uv[0][0], uv[0][1], [2]int{2, 2})
					for q := range s {
						s[q] *= t[q]
					}
				}
				if s[3] < 1./255 {
					return s, false
				}
				a := l0.sample(n[0]*.5+.5, .5-n[1]*.5, [2]int{})
				b := l1.sample(n[0]*.5+.5, .5-n[1]*.5, [2]int{})
				for q := 0; q < 3; q++ {
					s[q] = s[q]*a[q] + b[q]
				}
				return s, true
			})
		}
	}
}

// image shrinks the canvas to a picture, smoothing its edges.
func (c *canvas) image(size int) *image.NRGBA {
	out := image.NewNRGBA(image.Rect(0, 0, size, size))
	k := c.size / size
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			var s [3]float32
			n := float32(0)
			for j := 0; j < k; j++ {
				for i := 0; i < k; i++ {
					o := (y*k+j)*c.size + x*k + i
					if c.clear && math.IsInf(float64(c.depth[o]), -1) {
						continue
					}
					n++
					for q := range s {
						s[q] += c.pix[o*3+q]
					}
				}
			}
			if n > 0 {
				f := 255 / n
				out.SetNRGBA(x, y, color.NRGBA{uint8(s[0]*f + .5), uint8(s[1]*f + .5), uint8(s[2]*f + .5), uint8(255*n/float32(k*k) + .5)})
			}
		}
	}
	return out
}

func outfitTextures(name string) map[string]string {
	t := map[string]string{"dummy_tex_a": name + "_a", "dummy_tex_b": name + "_b"}
	if strings.HasSuffix(name, "00") || strings.HasSuffix(name, "07") {
		t["dummy_tex_a_g"], t["dummy_tex_b_g"] = name+"_a_g", name+"_b_g"
	}
	return t
}
