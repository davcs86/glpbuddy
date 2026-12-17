package fonts

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"regexp"
	"sync"
	"testing"
)

func sum(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func TestFontFilesAreHBTs(t *testing.T) {
	notice, err := os.ReadFile("NOTICE")
	if err != nil {
		t.Fatal(err)
	}
	for name, got := range map[string][]byte{"NotoSans-Regular.ttf": Regular(), "NotoSans-Bold.ttf": Bold()} {
		m := regexp.MustCompile(regexp.QuoteMeta(name) + `\s+[\d,]+ bytes\s+SHA-256 ([0-9a-f]{64})`).FindSubmatch(notice)
		if m == nil {
			t.Fatalf("NOTICE lists no SHA-256 for %s", name)
		}
		if s := sum(got); s != string(m[1]) {
			t.Errorf("%s sha256 = %s, NOTICE says %s", name, s, m[1])
		}
	}
	lic, err := os.ReadFile("LICENSE")
	if err != nil {
		t.Fatal(err)
	}
	if want := "cee9892f9f0cc8fe882c9e9537ee6a89621d86ee7ceaf70b02e2b2b1c25c061a"; sum(lic) != want || !regexp.MustCompile(want).Match(notice) {
		t.Error("LICENSE is not the one NOTICE lists")
	}
	r := Regular()
	r[0] ^= 0xff
	if sum(Regular()) == sum(r) {
		t.Error("a caller's change reached the embedded bytes")
	}
}

func TestCoverage(t *testing.T) {
	if err := Load(); err != nil {
		t.Fatal(err)
	}
	for _, r := range "AZaz09 ë€“”Łucja Ольга Ελένη\u00a0" {
		if !Covers(r) {
			t.Errorf("Covers(%U) = false, want true", r)
		}
	}
	for _, r := range []rune{'王', 0x1F600, 0, 7, '\n', '\t', 0x7f, 0x2028, 0xD800, -1, 0x110000} {
		if Covers(r) {
			t.Errorf("Covers(%U) = true, want false", r)
		}
	}
	if *regularSet != *boldSet {
		t.Error("Regular and Bold cover different sets")
	}
}

func TestEncode(t *testing.T) {
	for _, c := range []struct {
		in, out string
		sub     bool
	}{
		{"Zoë Ольга Ελένη", "Zoë Ольга Ελένη", false},
		{"王", "?", true},
		{"😀", "?", true},
		{"a\x00b", "a?b", true},
		{"\xff", "?", true},
		{"a\xe2\x82b", "a??b", true},
		{"", "", false},
	} {
		if out, sub := Encode(c.in); out != c.out || sub != c.sub {
			t.Errorf("Encode(%q) = %q, %v; want %q, %v", c.in, out, sub, c.out, c.sub)
		}
	}
}

func TestLoadFailure(t *testing.T) {
	t.Cleanup(func() { resetLoad(load) })
	boom := errors.New("boom")
	calls := 0
	resetLoad(func() error { calls++; return boom })
	for i := range 3 {
		if err := Load(); !errors.Is(err, ErrFontsUnavailable) || !errors.Is(err, boom) {
			t.Fatalf("call %d: Load() = %v, want ErrFontsUnavailable wrapping boom", i, err)
		}
	}
	if calls != 1 {
		t.Errorf("loader ran %d times, want 1", calls)
	}
	if out, sub := Encode("ab"); out != "??" || !sub {
		t.Errorf("Encode after a failed load = %q, %v", out, sub)
	}
	resetLoad(func() error { panic("bad table") })
	if err := Load(); !errors.Is(err, ErrFontsUnavailable) {
		t.Errorf("a panicking loader: Load() = %v", err)
	}
}

func resetLoad(l func() error) {
	loader, once, loadErr = l, sync.Once{}, nil
	regularSet, boldSet, regularZero, boldZero = nil, nil, nil, nil
}

func TestEncodeComposesAndDropsWhatHasNoWidth(t *testing.T) {
	for _, c := range []struct {
		in, out string
		sub     bool
	}{
		{"Jose\u0301 Garci\u0301a", "José García", false},
		{"Nguye\u0302\u0303n Thi\u0323 Ho\u0302\u0300ng", "Nguyễn Thị Hồng", false},
		{"a\u200db", "ab", true},
		{"a\u200bb", "ab", true},
		{"a\ufe0fb", "a?b", true}, // the fonts have no U+FE0F at all: it prints as any rune they lack
		{"q\u0301", "q", true},
		{"Sam \U0001F469\u200d\u2695\ufe0f", "Sam ???", true},
	} {
		if out, sub := Encode(c.in); out != c.out || sub != c.sub {
			t.Errorf("Encode(%q) = %q, %v; want %q, %v", c.in, out, sub, c.out, c.sub)
		}
	}
}

func TestZeroAdvanceIsReadFromTheFonts(t *testing.T) {
	if err := Load(); err != nil {
		t.Fatal(err)
	}
	for _, r := range []rune{0x0301, 0x0303, 0x0308, 0x0327, 0x200b, 0x200d} {
		if !regularZero.has(r) && !boldZero.has(r) {
			t.Errorf("%U has an advance, want none", r)
		}
	}
	for _, r := range "aZ0 é–…→" {
		if regularZero.has(r) || boldZero.has(r) {
			t.Errorf("%U has no advance, want one", r)
		}
	}
}
