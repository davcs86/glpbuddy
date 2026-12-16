// Package webpush sends Web Push messages: VAPID (RFC 8292) and aes128gcm payload encryption (RFC 8291, RFC 8188).
package webpush

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"strings"
)

// recordSize is RFC 8188's rs for the single record sent: a protocol value, not a tunable limit.
const recordSize = 4096

var (
	errEncrypt = errors.New("webpush: cannot encrypt the payload")
	errKeys    = errors.New("webpush: subscription keys are malformed")
)

// encrypt builds the aes128gcm body; as and salt are parameters only so the RFC 8291 vector can pin it.
func encrypt(plaintext []byte, ua *ecdh.PublicKey, auth []byte, as *ecdh.PrivateKey, salt []byte) ([]byte, error) {
	if ua == nil || as == nil || ua.Curve() != ecdh.P256() || as.Curve() != ecdh.P256() ||
		len(auth) != 16 || len(salt) != 16 || len(plaintext)+1+16 > recordSize {
		return nil, errEncrypt
	}
	secret, err := as.ECDH(ua)
	if err != nil {
		return nil, errEncrypt
	}
	uaPub, asPub := ua.Bytes(), as.PublicKey().Bytes()
	ikm, err := hkdf.Key(sha256.New, secret, auth, "WebPush: info\x00"+string(uaPub)+string(asPub), 32)
	if err != nil {
		return nil, errEncrypt
	}
	cek, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	if err != nil {
		return nil, errEncrypt
	}
	nonce, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	if err != nil {
		return nil, errEncrypt
	}
	block, err := aes.NewCipher(cek)
	if err != nil {
		return nil, errEncrypt
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, errEncrypt
	}
	header := make([]byte, 0, 16+4+1+len(asPub))
	header = append(header, salt...)
	header = binary.BigEndian.AppendUint32(header, recordSize)
	header = append(header, byte(len(asPub)))
	header = append(header, asPub...)
	record := append(append(make([]byte, 0, len(plaintext)+1), plaintext...), 0x02)
	return gcm.Seal(header, nonce, record, nil), nil
}

// ParseKeys reads a subscription's p256dh and auth, base64url with or without padding; errors never echo a key.
func ParseKeys(p256dh, auth string) (*ecdh.PublicKey, []byte, error) {
	pub, err := decode(p256dh)
	if err != nil {
		return nil, nil, errKeys
	}
	ua, err := ecdh.P256().NewPublicKey(pub)
	if err != nil {
		return nil, nil, errKeys
	}
	a, err := decode(auth)
	if err != nil || len(a) != 16 {
		return nil, nil, errKeys
	}
	return ua, a, nil
}

func decode(s string) ([]byte, error) {
	if strings.HasSuffix(s, "=") {
		return base64.URLEncoding.Strict().DecodeString(s)
	}
	return base64.RawURLEncoding.Strict().DecodeString(s)
}
