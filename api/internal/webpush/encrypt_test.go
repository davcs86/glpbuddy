package webpush

import (
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"testing"

	"github.com/davcs86/glpbuddy/api/internal/webpush/webpushtest"
)

func dec(t *testing.T, s string) []byte {
	t.Helper()
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// RFC 8291 Appendix A.
const (
	rfcPlaintext = "When I grow up, I want to be a watermelon"
	rfcASPrivate = "yfWPiYE-n46HLnH0KqZOF1fJJU3MYrct3AELtAQ-oRw"
	rfcUAPrivate = "q1dXpw3UpT5VOmu_cf_v6ih07Aems3njxI-JWgLcM94"
	rfcUAPublic  = "BCVxsr7N_eNgVRqvHtD0zTZsEc6-VV-JvLexhqUzORcxaOzi6-AYWXvTBHm4bjyPjs7Vd8pZGH6SRpkNtoIAiw4"
	rfcAuth      = "BTBZMqHH6r4Tts7J_aSIgg"
	rfcSalt      = "DGv6ra1nlYgDCS1FRnbzlw"
	rfcBody      = "DGv6ra1nlYgDCS1FRnbzlwAAEABBBP4z9KsN6nGRTbVYI_c7VJSPQTBtkgcy27mlmlMoZIIgDll6e3vCYLocInmYWAmS6TlzAC8wEqKK6PBru3jl7A_yl95bQpu6cVPTpK4Mqgkf1CXztLVBSt2Ks3oZwbuwXPXLWyouBWLVWGNWQexSgSxsj_Qulcy4a-fN"
)

func TestEncryptMatchesRFC8291Example(t *testing.T) {
	as, err := ecdh.P256().NewPrivateKey(dec(t, rfcASPrivate))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(as.PublicKey().Bytes(), dec(t, rfcBody)[21:86]) {
		t.Fatal("as_private does not give the body's keyid")
	}
	uaPriv, err := ecdh.P256().NewPrivateKey(dec(t, rfcUAPrivate))
	if err != nil {
		t.Fatal(err)
	}
	ua, err := ecdh.P256().NewPublicKey(dec(t, rfcUAPublic))
	if err != nil {
		t.Fatal(err)
	}
	if !uaPriv.PublicKey().Equal(ua) {
		t.Fatal("ua_private does not give ua_public")
	}
	got, err := encrypt([]byte(rfcPlaintext), ua, dec(t, rfcAuth), as, dec(t, rfcSalt))
	if err != nil {
		t.Fatal(err)
	}
	if enc := base64.RawURLEncoding.EncodeToString(got); enc != rfcBody {
		t.Fatalf("body\n got %s\nwant %s", enc, rfcBody)
	}
	pt, err := webpushtest.Decrypt(dec(t, rfcBody), uaPriv, dec(t, rfcAuth))
	if err != nil || string(pt) != rfcPlaintext {
		t.Fatalf("Decrypt of the RFC body: %q, %v", pt, err)
	}
}

func TestEncryptRoundTrip(t *testing.T) {
	ua, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	as, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	auth, salt := make([]byte, 16), make([]byte, 16)
	rand.Read(auth)
	rand.Read(salt)
	body, err := encrypt([]byte("Dose due"), ua.PublicKey(), auth, as, salt)
	if err != nil {
		t.Fatal(err)
	}
	pt, err := webpushtest.Decrypt(body, ua, auth)
	if err != nil || string(pt) != "Dose due" {
		t.Fatalf("got %q, %v", pt, err)
	}
	other := append([]byte(nil), auth...)
	other[0] ^= 1
	if _, err := webpushtest.Decrypt(body, ua, other); err == nil {
		t.Fatal("Decrypt accepted a wrong auth secret")
	}
	if _, err := encrypt([]byte("Dose due"), ua.PublicKey(), auth[:15], as, salt); err == nil {
		t.Fatal("15-byte auth accepted")
	}
	if _, err := encrypt([]byte("Dose due"), ua.PublicKey(), auth, as, salt[:15]); err == nil {
		t.Fatal("15-byte salt accepted")
	}
}
