// Package webpushtest is test support: it opens a Web Push body as a user agent would (RFC 8291, RFC 8188).
package webpushtest

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/sha256"
	"encoding/binary"
	"errors"
)

var errBody = errors.New("webpushtest: body does not decrypt")

// Decrypt opens a one-record aes128gcm body with the subscription's private key and auth secret.
func Decrypt(body []byte, ua *ecdh.PrivateKey, auth []byte) ([]byte, error) {
	if ua == nil || len(auth) != 16 || len(body) < 21 {
		return nil, errBody
	}
	salt, rs, idlen := body[:16], binary.BigEndian.Uint32(body[16:20]), int(body[20])
	if rs < 18 || idlen != 65 || len(body) < 21+idlen {
		return nil, errBody
	}
	keyid, record := body[21:21+idlen], body[21+idlen:]
	if len(record) < 17 || uint64(len(record)) > uint64(rs) {
		return nil, errBody
	}
	as, err := ecdh.P256().NewPublicKey(keyid)
	if err != nil {
		return nil, errBody
	}
	secret, err := ua.ECDH(as)
	if err != nil {
		return nil, errBody
	}
	keyInfo := append(append([]byte("WebPush: info\x00"), ua.PublicKey().Bytes()...), keyid...)
	ikm, err := hkdf.Key(sha256.New, secret, auth, string(keyInfo), 32)
	if err != nil {
		return nil, errBody
	}
	cek, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	if err != nil {
		return nil, errBody
	}
	nonce, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	if err != nil {
		return nil, errBody
	}
	block, err := aes.NewCipher(cek)
	if err != nil {
		return nil, errBody
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, errBody
	}
	pt, err := gcm.Open(nil, nonce, record, nil)
	if err != nil {
		return nil, errBody
	}
	// The only record is the last: padding zeros follow a 0x02 delimiter.
	pt = bytes.TrimRight(pt, "\x00")
	if len(pt) == 0 || pt[len(pt)-1] != 0x02 {
		return nil, errBody
	}
	return pt[:len(pt)-1], nil
}
