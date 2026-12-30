package web

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"strings"
	"time"
)

// A key carries its own number and term, signed by the server. So there is no database:
// nothing to lose when a free server falls asleep, and nothing to steal.

const (
	prefix  = "vid_"
	KeyDays = 365
)

type Keys struct {
	Secret  []byte
	Revoked map[string]bool // numbers of the keys that were taken back
}

func (k Keys) sign(b []byte) []byte {
	m := hmac.New(sha256.New, k.Secret)
	m.Write(b)
	return m.Sum(nil)[:16]
}

func (k Keys) New(now time.Time) (key, id string, ends time.Time) {
	b := make([]byte, 12)
	rand.Read(b[:8])
	ends = now.Add(KeyDays * 24 * time.Hour).Truncate(time.Second).UTC()
	binary.BigEndian.PutUint32(b[8:], uint32(ends.Unix()))
	return prefix + base64.RawURLEncoding.EncodeToString(append(b, k.sign(b)...)), hex.EncodeToString(b[:8]), ends
}

// Check gives the number of a good key.
func (k Keys) Check(key string, now time.Time) (id string, ok bool) {
	text, ok := strings.CutPrefix(key, prefix)
	b, err := base64.RawURLEncoding.Strict().DecodeString(text)
	if !ok || err != nil || len(b) != 28 || !hmac.Equal(b[12:], k.sign(b[:12])) {
		return "", false
	}
	id = hex.EncodeToString(b[:8])
	return id, now.Unix() < int64(binary.BigEndian.Uint32(b[8:])) && !k.Revoked[id]
}
