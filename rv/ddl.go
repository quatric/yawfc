package rv

import (
	"bytes"
	"encoding/binary"
	"errors"
)

// W writes Quazal DDL primitives (little endian).
type W struct{ bytes.Buffer }

func (w *W) U8(v byte)    { w.WriteByte(v) }
func (w *W) U16(v uint16) { w.Write(binary.LittleEndian.AppendUint16(nil, v)) }
func (w *W) U32(v uint32) { w.Write(binary.LittleEndian.AppendUint32(nil, v)) }

// Str writes a u16 length (including NUL) + bytes + NUL.
func (w *W) Str(s string) { w.U16(uint16(len(s) + 1)); w.WriteString(s); w.WriteByte(0) }

// Buf writes a Quazal Buffer: u32 length + bytes.
func (w *W) Buf(b []byte) { w.U32(uint32(len(b))); w.Write(b) }

// QBuf writes a Quazal qBuffer: u16 length + bytes.
func (w *W) QBuf(b []byte) { w.U16(uint16(len(b))); w.Write(b) }

var errShort = errors.New("rv: short read")

// R reads DDL primitives; the first failure sticks in Err.
type R struct {
	B   []byte
	Err error
}

func (r *R) take(n int) []byte {
	if r.Err != nil || n < 0 || len(r.B) < n {
		r.Err = errShort
		return make([]byte, max(n, 0))
	}
	v := r.B[:n]
	r.B = r.B[n:]
	return v
}
func (r *R) U8() byte    { return r.take(1)[0] }
func (r *R) U16() uint16 { return binary.LittleEndian.Uint16(r.take(2)) }
func (r *R) U32() uint32 { return binary.LittleEndian.Uint32(r.take(4)) }
func (r *R) Str() string {
	n := int(r.U16())
	s := r.take(n)
	return string(bytes.TrimRight(s, "\x00"))
}
func (r *R) Buf() []byte  { return append([]byte(nil), r.take(int(r.U32()))...) }
func (r *R) QBuf() []byte { return append([]byte(nil), r.take(int(r.U16()))...) }
