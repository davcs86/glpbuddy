package webpush

import (
	"bytes"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"strings"
	"testing"
	"time"
)

func newKey(t *testing.T) (*ecdsa.PrivateKey, string) {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := k.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	return k, base64.RawURLEncoding.EncodeToString(raw)
}

func TestParsePrivateKey(t *testing.T) {
	k, s := newKey(t)
	got, err := ParsePrivateKey(s)
	if err != nil {
		t.Fatal(err)
	}
	pub, err := k.PublicKey.ECDH()
	if err != nil {
		t.Fatal(err)
	}
	want := base64.RawURLEncoding.EncodeToString(pub.Bytes())
	if p := PublicKey(got); p != want || len(p) != 87 {
		t.Fatalf("PublicKey = %q, want %q", p, want)
	}
	for name, in := range map[string]string{
		"42 characters":  s[:42],
		"44 characters":  s + "A",
		"padding":        s[:42] + "=",
		"not base64url":  s[:42] + "+",
		"zero scalar":    strings.Repeat("A", 43),
		"empty":          "",
		"standard alpha": s[:41] + "/A",
	} {
		_, err := ParsePrivateKey(in)
		if err == nil {
			t.Errorf("%s accepted", name)
			continue
		}
		if in != "" && strings.Contains(err.Error(), in) {
			t.Errorf("%s: error %q echoes the input", name, err)
		}
	}
}

func TestValidSubject(t *testing.T) {
	for in, want := range map[string]bool{
		"https://glpbuddy.example":    true,
		"https://glpbuddy.example/":   true,
		"http://glpbuddy.example":     false,
		"mailto:a@b.example":          false,
		"https://u@glpbuddy.example":  false,
		"https://glpbuddy.example/?q": false,
		"https://glpbuddy.example/#f": false,
		"":                            false,
	} {
		if got := ValidSubject(in); got != want {
			t.Errorf("ValidSubject(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestValidEndpoint(t *testing.T) {
	long := "https://push.example/" + strings.Repeat("a", 2049-len("https://push.example/"))
	for in, want := range map[string]bool{
		"https://fcm.googleapis.com/fcm/send/x": true,
		"https://push.example:443/x":            true,
		long[:2048]:                             true,
		"https://fcm2.googleapis.com/x":         true,
		"https://1a.push.example/x":             true,
		"https://push.example1/x":               true,
		"https://2130706433/x":                  false,
		"https://127.1/x":                       false,
		"https://0x7f.1/x":                      false,
		"https://0X7F.1/x":                      false,
		"https://push.0x7f/x":                   false,
		"https://push.123/x":                    false,
		"https://017700000001./x":               false,
		"http://push.example/x":                 false,
		"https://10.0.0.5/x":                    false,
		"https://[::1]/x":                       false,
		"https://localhost/x":                   false,
		"https://a.localhost/x":                 false,
		"https://LOCALHOST./x":                  false,
		"https://u@push.example/x":              false,
		"https://push.example:8443/x":           false,
		long:                                    false,
		"":                                      false,
	} {
		if got := ValidEndpoint(in); got != want {
			t.Errorf("ValidEndpoint(%.40q…) = %v, want %v", in, got, want)
		}
	}
}

func TestSignerAuthorization(t *testing.T) {
	k, _ := newKey(t)
	const subject = "https://glpbuddy.example"
	s, err := NewSigner(k, subject)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1_900_000_000, 0)
	h, err := s.Authorization("https://push.example/send/x", now)
	if err != nil {
		t.Fatal(err)
	}
	rest, ok := strings.CutPrefix(h, "vapid t=")
	jwt, kv, ok2 := strings.Cut(rest, ", k=")
	if !ok || !ok2 {
		t.Fatalf("shape %q", h)
	}
	if kv != PublicKey(k) {
		t.Fatalf("k = %q, want %q", kv, PublicKey(k))
	}
	parts := strings.Split(jwt, ".")
	if len(parts) != 3 {
		t.Fatalf("jwt has %d parts", len(parts))
	}
	if hdr := string(dec(t, parts[0])); hdr != `{"typ":"JWT","alg":"ES256"}` {
		t.Fatalf("header %s", hdr)
	}
	var claims struct {
		Aud string `json:"aud"`
		Exp int64  `json:"exp"`
		Sub string `json:"sub"`
	}
	if err := json.Unmarshal(dec(t, parts[1]), &claims); err != nil {
		t.Fatal(err)
	}
	if claims.Aud != "https://push.example" || claims.Exp != now.Add(12*time.Hour).Unix() || claims.Sub != subject {
		t.Fatalf("claims %+v", claims)
	}
	sig := dec(t, parts[2])
	if len(sig) != 64 {
		t.Fatalf("signature is %d bytes", len(sig))
	}
	d := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if !ecdsa.Verify(&k.PublicKey, d[:], new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:])) {
		t.Fatal("signature does not verify")
	}
	if _, err := NewSigner(k, "http://glpbuddy.example"); err == nil {
		t.Fatal("http subject accepted")
	}
	if _, err := NewSigner(nil, subject); err == nil {
		t.Fatal("nil key accepted")
	}
}

func TestParseKeys(t *testing.T) {
	ua, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pub := ua.PublicKey().Bytes()
	auth := make([]byte, 16)
	rand.Read(auth)
	for name, e := range map[string]*base64.Encoding{"unpadded": base64.RawURLEncoding, "padded": base64.URLEncoding} {
		k, a, err := ParseKeys(e.EncodeToString(pub), e.EncodeToString(auth))
		if err != nil || !bytes.Equal(k.Bytes(), pub) || !bytes.Equal(a, auth) {
			t.Errorf("%s: %v", name, err)
		}
	}
	enc := base64.RawURLEncoding.EncodeToString
	offCurve := append([]byte{4}, bytes.Repeat([]byte{1}, 64)...)
	for name, in := range map[string][2]string{
		"64-byte p256dh":   {enc(pub[1:]), enc(auth)},
		"off-curve p256dh": {enc(offCurve), enc(auth)},
		"15-byte auth":     {enc(pub), enc(auth[:15])},
		"not base64url":    {"*" + enc(pub), enc(auth)},
	} {
		_, _, err := ParseKeys(in[0], in[1])
		if err == nil {
			t.Errorf("%s accepted", name)
			continue
		}
		for _, v := range in {
			if strings.Contains(err.Error(), v) {
				t.Errorf("%s: error %q echoes a key", name, err)
			}
		}
	}
}
