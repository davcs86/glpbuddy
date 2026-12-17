package fonts

import (
	"encoding/binary"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// fallbackRune stands in for a rune the fonts cannot print.
const fallbackRune = '?'

var errMalformed = errors.New("malformed cmap")

// set holds the BMP code points a font maps to a glyph other than .notdef.
type set [0x10000 / 64]uint64

func (s *set) add(c uint32)       { s[c/64] |= 1 << (c % 64) }
func (s *set) has(r rune) bool    { return r >= 0 && r <= 0xffff && s[r/64]&(1<<(r%64)) != 0 }
func u16(b []byte, off int) int   { return int(binary.BigEndian.Uint16(b[off:])) }
func u32(b []byte, off int) int64 { return int64(binary.BigEndian.Uint32(b[off:])) }

// Covers reports whether both fonts print r; false when Load failed.
func Covers(r rune) bool {
	if Load() != nil || r < 0 || r > 0xffff || !utf8.ValidRune(r) {
		return false
	}
	if unicode.IsControl(r) || unicode.In(r, unicode.Zl, unicode.Zp) {
		return false
	}
	return regularSet.has(r) && boldSet.has(r)
}

// Encode composes s (NFC), then replaces each rune the fonts cannot print, and each invalid byte, with fallbackRune
// and drops each rune without an advance in either font, which the writer cannot place; substituted says it did either.
func Encode(s string) (out string, substituted bool) {
	s = norm.NFC.String(s)
	var b strings.Builder
	b.Grow(len(s))
	for s != "" {
		r, n := utf8.DecodeRuneInString(s)
		s = s[n:]
		switch {
		case (r == utf8.RuneError && n == 1) || !Covers(r):
			r, substituted = fallbackRune, true
		case regularZero.has(r) || boldZero.has(r):
			substituted = true
			continue
		}
		b.WriteRune(r)
	}
	return b.String(), substituted
}

// table is the font's table tag; every offset is bounds-checked.
func table(f []byte, tag string) ([]byte, error) {
	if len(f) < 12 {
		return nil, errMalformed
	}
	numTables := u16(f, 4)
	if len(f) < 12+16*numTables {
		return nil, errMalformed
	}
	for i := range numTables {
		rec := 12 + 16*i
		if string(f[rec:rec+4]) != tag {
			continue
		}
		off, length := u32(f, rec+8), u32(f, rec+12)
		if off+length > int64(len(f)) {
			return nil, errMalformed
		}
		return f[off : off+length], nil
	}
	return nil, errMalformed
}

// noAdvance reports, per glyph, whether fpdf gives it a width of zero: an advance that rounds to 0 in thousandths of
// an em, or one of 2^15 and over (hmtx, with the last metric repeating past numberOfHMetrics).
func noAdvance(f []byte) (func(glyph uint32) bool, error) {
	head, err := table(f, "head")
	if err != nil || len(head) < 20 {
		return nil, errMalformed
	}
	hhea, err := table(f, "hhea")
	if err != nil || len(hhea) < 36 {
		return nil, errMalformed
	}
	hmtx, err := table(f, "hmtx")
	if err != nil {
		return nil, err
	}
	upem, metrics := u16(head, 18), u16(hhea, 34)
	if upem == 0 || metrics == 0 || len(hmtx) < 4*metrics {
		return nil, errMalformed
	}
	return func(glyph uint32) bool {
		adv := u16(hmtx, 4*min(int(glyph), metrics-1))
		return adv >= 1<<15 || 2*adv*1000 < upem
	}, nil
}

// parseCmap reads the best Unicode cmap subtable (format 12, else 4) into the code points mapped to a glyph and, of
// those, the ones whose glyph has no advance; every offset is bounds-checked.
func parseCmap(f []byte) (covered, zero *set, err error) {
	cmap, _ := table(f, "cmap")
	if len(cmap) < 4 {
		return nil, nil, errMalformed
	}
	none, err := noAdvance(f)
	if err != nil {
		return nil, nil, err
	}
	covered, zero = new(set), new(set)
	add := func(c, glyph uint32) {
		covered.add(c)
		if none(glyph) {
			zero.add(c)
		}
	}
	n := u16(cmap, 2)
	if len(cmap) < 4+8*n {
		return nil, nil, errMalformed
	}
	var best []byte
	for i := range n {
		rec := 4 + 8*i
		platform, encoding := u16(cmap, rec), u16(cmap, rec+2)
		if platform != 0 && !(platform == 3 && (encoding == 1 || encoding == 10)) {
			continue
		}
		off := u32(cmap, rec+4)
		if off+2 > int64(len(cmap)) {
			return nil, nil, errMalformed
		}
		sub := cmap[off:]
		switch u16(sub, 0) {
		case 12:
			best = sub
		case 4:
			if best == nil {
				best = sub
			}
		}
		if best != nil && u16(best, 0) == 12 {
			break
		}
	}
	if best == nil {
		return nil, nil, errMalformed
	}
	if u16(best, 0) == 12 {
		err = parseFormat12(best, add)
	} else {
		err = parseFormat4(best, add)
	}
	if err != nil {
		return nil, nil, err
	}
	return covered, zero, nil
}

func parseFormat4(b []byte, add func(c, glyph uint32)) error {
	if len(b) < 14 {
		return errMalformed
	}
	length, segX2 := u16(b, 2), u16(b, 6)
	if length > len(b) || segX2 == 0 || segX2%2 != 0 || length < 16+4*segX2 {
		return errMalformed
	}
	b = b[:length]
	n := segX2 / 2
	ends, starts, deltas, ranges := 14, 16+2*n, 16+4*n, 16+6*n
	prevEnd := -1
	for i := range n {
		start, end := u16(b, starts+2*i), u16(b, ends+2*i)
		delta, ro := u16(b, deltas+2*i), u16(b, ranges+2*i)
		if start > end || start <= prevEnd || ro%2 != 0 {
			return errMalformed
		}
		prevEnd = end
		if ro != 0 && ranges+2*i+ro+2*(end-start)+2 > length {
			return errMalformed
		}
		for c := start; c <= end; c++ {
			g := c
			if ro != 0 {
				if g = u16(b, ranges+2*i+ro+2*(c-start)); g == 0 {
					continue
				}
			}
			if glyph := (g + delta) & 0xffff; glyph != 0 {
				add(uint32(c), uint32(glyph))
			}
		}
	}
	return nil
}

func parseFormat12(b []byte, add func(c, glyph uint32)) error {
	if len(b) < 16 {
		return errMalformed
	}
	length, groups := u32(b, 4), u32(b, 12)
	if length > int64(len(b)) || 16+12*groups > length {
		return errMalformed
	}
	prevEnd := int64(-1)
	for i := range int(groups) {
		g := 16 + 12*i
		start, end, glyph := u32(b, g), u32(b, g+4), u32(b, g+8)
		if start > end || end > unicode.MaxRune || start <= prevEnd {
			return errMalformed
		}
		prevEnd = end
		for c := start; c <= min(end, 0xffff); c++ {
			if glyph+c-start != 0 {
				add(uint32(c), uint32(glyph+c-start))
			}
		}
	}
	return nil
}
