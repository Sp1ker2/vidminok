package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func server(header string) (*Server, http.Handler) {
	s := New(Keys{Secret: []byte("secret"), Revoked: map[string]bool{}}, header, fstest.MapFS{"index.html": {Data: []byte("сайт")}})
	return s, s.Handler()
}

func ask(h http.Handler, method, url, body string, headers ...string) (*httptest.ResponseRecorder, map[string]any) {
	r := httptest.NewRequest(method, url, strings.NewReader(body))
	for i := 0; i < len(headers); i += 2 {
		r.Header.Set(headers[i], headers[i+1])
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	var out map[string]any
	json.Unmarshal(w.Body.Bytes(), &out)
	return w, out
}

func TestAnswers(t *testing.T) {
	_, h := server("")
	if _, a := ask(h, "GET", "/v1/name?full=%D0%9C%D0%B0%D1%80%D1%96%D1%8F+%D0%9A%D0%BE%D0%B2%D0%B0%D0%BB%D1%8C", ""); a["greeting"] != "Шановна Маріє" || a["cases"].(map[string]any)["dative"] != "Коваль Марії" {
		t.Error(a)
	}
	if _, a := ask(h, "GET", "/v1/count?n=5&one=a&few=b&many=c", ""); a["text"] != "5 c" {
		t.Error(a)
	}
	_, a := ask(h, "POST", "/v1/names", `{"names":[{"full":"Ігор"},{"full":"???"}]}`)
	list := a["names"].([]any)
	if list[0].(map[string]any)["name"].(map[string]any)["greeting"] != "Шановний Ігорю" || list[1].(map[string]any)["name"] != nil || list[1].(map[string]any)["error"] == "" {
		t.Error(a)
	}
	for url, want := range map[string]int{"/v1/name": 422, "/v1/nothing": 404, "/v1/money?amount=x": 422, "/v1/number?n=-1": 422, "/": 200} {
		if w, _ := ask(h, "GET", url, ""); w.Code != want {
			t.Error(url, w.Code)
		}
	}
	if w, _ := ask(h, "POST", "/v1/names", strings.Repeat("a", 70<<10)); w.Code != 413 {
		t.Error("a big request", w.Code)
	}
	if w, _ := ask(h, "OPTIONS", "/v1/names", ""); w.Code != 204 || w.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Error("another site cannot ask", w.Code)
	}
}

func TestAKeyGivesMore(t *testing.T) {
	s, h := server("")
	w, a := ask(h, "POST", "/v1/keys", "")
	if w.Code != 201 {
		t.Fatal(w.Code, a)
	}
	key := "Bearer " + a["key"].(string)
	for range Free {
		ask(h, "GET", "/v1/number?n=1", "")
	}
	if w, _ := ask(h, "GET", "/v1/number?n=1", ""); w.Code != 429 || w.Header().Get("Retry-After") == "" {
		t.Error("no limit without a key", w.Code)
	}
	if w, _ := ask(h, "GET", "/v1/number?n=1", "", "Authorization", key); w.Code != 200 || w.Header().Get("RateLimit-Remaining") != "599" {
		t.Error("the key does not help", w.Code, w.Header())
	}
	s.Keys.Revoked[a["id"].(string)] = true
	if _, ok := s.Keys.Check(a["key"].(string), time.Now()); ok {
		t.Error("a key that was taken back works")
	}
}

func TestAKeyCannotBeMadeUp(t *testing.T) {
	k := Keys{Secret: []byte("secret")}
	now := time.Now()
	key, _, _ := k.New(now)
	if _, ok := k.Check(key, now); !ok {
		t.Fatal("a good key does not work")
	}
	if _, ok := k.Check(key, now.Add((KeyDays+1)*24*time.Hour)); ok {
		t.Error("the term is over, and it works")
	}
	if _, ok := (Keys{Secret: []byte("another")}).Check(key, now); ok {
		t.Error("a key of another server works")
	}
	for i := len(prefix); i < len(key); i++ {
		c := byte('A')
		if key[i] == c {
			c = 'B'
		}
		if _, ok := k.Check(key[:i]+string(c)+key[i+1:], now); ok {
			t.Fatal("a changed key works", i)
		}
	}
	for _, bad := range []string{"", "vid_", "vid_AAAA", key + "A", key[4:]} {
		if _, ok := k.Check(bad, now); ok {
			t.Error(bad)
		}
	}
}

func TestKeysCannotBeHoarded(t *testing.T) {
	_, h := server("")
	last := 0
	for range perDay + 1 {
		w, _ := ask(h, "POST", "/v1/keys", "")
		last = w.Code
	}
	if last != 429 {
		t.Error(last)
	}
}

func TestWhoIsAsking(t *testing.T) {
	s, _ := server("")
	proxied, _ := server("X-Real-IP")
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("X-Real-IP", "2001:db8:1:2:3:4:5:6")
	if got := s.address(r); got != "192.0.2.1" {
		t.Error("anybody can write another address in a header:", got)
	}
	if got := proxied.address(r); got != "2001:db8:1:2::/64" {
		t.Error(got)
	}
}

func TestTheLimitForgets(t *testing.T) {
	l, now := NewLimit(time.Minute), time.Now()
	l.Take("a", 1, now)
	if left, _ := l.Take("a", 1, now); left != -1 {
		t.Error(left)
	}
	if left, _ := l.Take("a", 1, now.Add(time.Minute)); left != 0 {
		t.Error(left)
	}
}
