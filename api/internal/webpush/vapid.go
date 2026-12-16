package webpush

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"github.com/davcs86/glpbuddy/api/internal/constants"
)

var (
	errPrivateKey = errors.New("webpush: VAPID private key is not 43 base64url characters of a P-256 scalar")
	errSubject    = errors.New("webpush: VAPID subject is not an https URL with a host")
	errEndpoint   = errors.New("webpush: endpoint is not an https URL with a host")
	errSign       = errors.New("webpush: cannot sign the VAPID token")
)

var b64 = base64.RawURLEncoding

// ParsePrivateKey reads 43 unpadded base64url characters of a non-zero P-256 scalar; errors never echo s.
func ParsePrivateKey(s string) (*ecdsa.PrivateKey, error) {
	if len(s) != 43 {
		return nil, errPrivateKey
	}
	d, err := b64.Strict().DecodeString(s)
	if err != nil {
		return nil, errPrivateKey
	}
	k, err := ecdsa.ParseRawPrivateKey(elliptic.P256(), d)
	if err != nil {
		return nil, errPrivateKey
	}
	return k, nil
}

// PublicKey is the uncompressed point, unpadded base64url: the applicationServerKey and VAPID's k=.
func PublicKey(k *ecdsa.PrivateKey) string {
	pub, err := k.PublicKey.ECDH()
	if err != nil {
		return ""
	}
	return b64.EncodeToString(pub.Bytes())
}

// ValidSubject: an https URL with a host and no user info, query or fragment.
func ValidSubject(s string) bool {
	u, err := url.Parse(s)
	return err == nil && u.Scheme == "https" && u.Opaque == "" && u.Hostname() != "" && u.User == nil &&
		u.RawQuery == "" && !u.ForceQuery && u.Fragment == "" && u.RawFragment == ""
}

// ValidEndpoint: an https URL whose host is a DNS name other than localhost, no user info, no port but 443.
func ValidEndpoint(endpoint string) bool {
	if len(endpoint) > constants.MaxPushEndpointLen {
		return false
	}
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.Opaque != "" || u.User != nil {
		return false
	}
	host := u.Hostname()
	if host == "" || (u.Port() != "" && u.Port() != "443") {
		return false
	}
	if _, err := netip.ParseAddr(host); err == nil {
		return false
	}
	name := strings.ToLower(strings.TrimSuffix(host, "."))
	if name == "localhost" || strings.HasSuffix(name, ".localhost") {
		return false
	}
	for _, l := range strings.Split(name, ".") {
		if numericLabel(l) {
			return false
		}
	}
	return true
}

// numericLabel is a label some resolvers read as legacy IPv4 (2130706433, 127.1, 0x7f.1).
func numericLabel(l string) bool {
	if h, ok := strings.CutPrefix(l, "0x"); ok {
		return strings.Trim(h, "0123456789abcdef") == ""
	}
	return strings.Trim(l, "0123456789") == ""
}

type Signer struct {
	key     *ecdsa.PrivateKey
	pub     string
	subject string
}

func NewSigner(k *ecdsa.PrivateKey, subject string) (*Signer, error) {
	if k == nil {
		return nil, errPrivateKey
	}
	if !ValidSubject(subject) {
		return nil, errSubject
	}
	pub := PublicKey(k)
	if pub == "" {
		return nil, errPrivateKey
	}
	return &Signer{key: k, pub: pub, subject: subject}, nil
}

// Authorization is the header value for one endpoint; errors never echo the endpoint.
func (s *Signer) Authorization(endpoint string, now time.Time) (string, error) {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" {
		return "", errEndpoint
	}
	claims, err := json.Marshal(struct {
		Aud string `json:"aud"`
		Exp int64  `json:"exp"`
		Sub string `json:"sub"`
	}{origin(u), now.Add(constants.PushJWTLifetime).Unix(), s.subject})
	if err != nil {
		return "", errSign
	}
	signing := b64.EncodeToString([]byte(`{"typ":"JWT","alg":"ES256"}`)) + "." + b64.EncodeToString(claims)
	h := sha256.Sum256([]byte(signing))
	r, ss, err := ecdsa.Sign(rand.Reader, s.key, h[:])
	if err != nil {
		return "", errSign
	}
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	ss.FillBytes(sig[32:])
	return "vapid t=" + signing + "." + b64.EncodeToString(sig) + ", k=" + s.pub, nil
}

// origin serialises scheme and host, the port only when it is not 443.
func origin(u *url.URL) string {
	host := strings.ToLower(u.Hostname())
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	if p := u.Port(); p != "" && p != "443" {
		host += ":" + p
	}
	return "https://" + host
}
