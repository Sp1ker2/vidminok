// Package web is the server around the answers: keys, limits, headers.
package web

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"vidminok/server/internal/api"
)

const (
	Free   = 60  // requests a minute from one address without a key
	Keyed  = 600 // requests a minute with a key
	perDay = 5   // new keys for one address
)

type Server struct {
	Keys     Keys
	IPHeader string // where the proxy in front puts the address of the visitor; empty if there is no proxy
	Site     fs.FS
	minute   *Limit
	day      *Limit
}

func New(keys Keys, ipHeader string, site fs.FS) *Server {
	return &Server{Keys: keys, IPHeader: ipHeader, Site: site, minute: NewLimit(time.Minute), day: NewLimit(24 * time.Hour)}
}

// address is that of the visitor. A home with IPv6 has billions of them, so its whole network counts as one.
func (s *Server) address(r *http.Request) string {
	text := r.RemoteAddr
	if s.IPHeader != "" {
		text = r.Header.Get(s.IPHeader)
	} else if p, err := netip.ParseAddrPort(text); err == nil {
		text = p.Addr().String()
	}
	a, err := netip.ParseAddr(strings.TrimSpace(text))
	if err != nil {
		return "unknown"
	}
	if a = a.Unmap(); a.Is6() {
		p, _ := a.Prefix(64)
		return p.String()
	}
	return a.String()
}

func write(w http.ResponseWriter, a api.Answer) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store") // names of people do not belong in caches
	w.WriteHeader(a.Status)
	json.NewEncoder(w).Encode(a.Body)
}

func (s *Server) api(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Access-Control-Allow-Origin", "*") // no cookies here, so any site may ask
	h.Set("Access-Control-Expose-Headers", "RateLimit-Remaining, Retry-After")
	if r.Method == http.MethodOptions {
		h.Set("Access-Control-Allow-Methods", "GET, POST")
		h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		h.Set("Access-Control-Max-Age", "86400")
		w.WriteHeader(204)
		return
	}
	now, who, most := time.Now(), s.address(r), Free
	if key, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok {
		if id, good := s.Keys.Check(key, now); good {
			who, most = "key "+id, Keyed
		} else if left, again := s.minute.Take(who, Free, now); left < 0 {
			tooMany(w, again)
			return
		} else {
			write(w, api.Fail(401, "bad_key", "Ключ невідомий або його термін минув"))
			return
		}
	}
	left, again := s.minute.Take(who, most, now)
	if left < 0 {
		tooMany(w, again)
		return
	}
	h.Set("RateLimit-Remaining", strconv.Itoa(left))
	if r.Method == "POST" && r.URL.Path == "/v1/keys" {
		s.newKey(w, r, now)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
	if err != nil {
		var big *http.MaxBytesError
		if errors.As(err, &big) {
			write(w, api.Fail(413, "too_big", "Запит завеликий: до 64 КБ"))
		}
		return
	}
	a, ok := api.Serve(r.Method, r.URL.Path, r.URL.Query(), body)
	if !ok {
		a = api.Fail(404, "not_found", "Такої адреси немає. Опис: /docs/")
	}
	write(w, a)
}

func tooMany(w http.ResponseWriter, again time.Duration) {
	w.Header().Set("Retry-After", strconv.Itoa(int(again.Seconds())+1))
	write(w, api.Fail(429, "rate_limited", "Забагато запитів, спробуйте трохи пізніше"))
}

func (s *Server) newKey(w http.ResponseWriter, r *http.Request, now time.Time) {
	if left, again := s.day.Take(s.address(r), perDay, now); left < 0 {
		tooMany(w, again)
		return
	}
	key, id, ends := s.Keys.New(now)
	write(w, api.Answer{Status: 201, Body: map[string]any{"key": key, "id": id, "expiresAt": ends, "perMinute": Keyed}})
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "ok") })
	mux.HandleFunc("/v1/", s.api)
	files := http.FileServerFS(s.Site)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		files.ServeHTTP(w, r)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors https://sp1ker2.github.io")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Strict-Transport-Security", "max-age=31536000")
		mux.ServeHTTP(w, r)
	})
}
