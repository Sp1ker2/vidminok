// Package api answers requests. It knows nothing about the network: the same code
// works behind a server and, compiled to WebAssembly, inside of a browser.
package api

import (
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"vidminok/server/internal/names"
	"vidminok/server/internal/numbers"
)

const MostNames = 100

type Answer struct {
	Status int
	Body   any
}

type failure struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func Fail(status int, code, message string) Answer {
	var f failure
	f.Error.Code, f.Error.Message = code, message
	return Answer{status, f}
}

type Cases struct {
	Nominative   string `json:"nominative"`
	Genitive     string `json:"genitive"`
	Dative       string `json:"dative"`
	Accusative   string `json:"accusative"`
	Instrumental string `json:"instrumental"`
	Locative     string `json:"locative"`
	Vocative     string `json:"vocative"`
}

type Name struct {
	Family     string       `json:"family"`
	Given      string       `json:"given"`
	Patronymic string       `json:"patronymic"`
	Gender     names.Gender `json:"gender"`
	Greeting   string       `json:"greeting"`
	Cases      Cases        `json:"cases"`
}

func name(full, gender string) (Name, Answer) {
	g := names.Gender(gender)
	if g != names.Unknown && g != names.Male && g != names.Female {
		return Name{}, Fail(422, "bad_gender", "gender: m або f")
	}
	p, err := names.Parse(full, g)
	if err != nil {
		code := "bad_name"
		if errors.Is(err, names.ErrGender) {
			code = "unknown_gender"
		}
		return Name{}, Fail(422, code, err.Error())
	}
	d := p.Decline()
	c := d.Cases
	return Name{d.Family, d.Given, d.Patronymic, d.Gender, d.Greeting, Cases{c[0], c[1], c[2], c[3], c[4], c[5], c[6]}}, Answer{Status: 200}
}

// Serve answers a request. ok is false if there is no such address.
func Serve(method, path string, q url.Values, body []byte) (a Answer, ok bool) {
	switch method + " " + path {
	case "GET /v1/name":
		n, a := name(q.Get("full"), q.Get("gender"))
		if a.Status == 200 {
			a.Body = n
		}
		return a, true
	case "POST /v1/names":
		return many(body), true
	case "GET /v1/count":
		return count(q), true
	case "GET /v1/number":
		return number(q), true
	case "GET /v1/money":
		code := q.Get("currency")
		if code == "" {
			code = "UAH"
		}
		text, err := numbers.Money(q.Get("amount"), code)
		if err != nil {
			return Fail(422, "bad_amount", err.Error()), true
		}
		return Answer{200, map[string]string{"text": text}}, true
	}
	return Answer{}, false
}

type one struct {
	Name  *Name  `json:"name"`
	Error string `json:"error"`
}

// many declines a list. A bad line does not spoil the others: a table of clients always has one.
func many(body []byte) Answer {
	var in struct {
		Names []struct {
			Full   string `json:"full"`
			Gender string `json:"gender"`
		} `json:"names"`
	}
	if json.Unmarshal(body, &in) != nil {
		return Fail(400, "bad_json", `Потрібен JSON: {"names": [{"full": "Марія Коваленко"}]}`)
	}
	if len(in.Names) == 0 || len(in.Names) > MostNames {
		return Fail(422, "bad_size", "Від 1 до 100 імен за раз")
	}
	out := make([]one, len(in.Names))
	for i, x := range in.Names {
		n, a := name(x.Full, x.Gender)
		if a.Status == 200 {
			out[i].Name = &n
		} else {
			out[i].Error = a.Body.(failure).Error.Message
		}
	}
	return Answer{200, map[string]any{"names": out}}
}

func whole(s string) (int64, bool) {
	n, err := strconv.ParseInt(s, 10, 64)
	return n, err == nil && n >= 0 && n <= numbers.Most
}

func count(q url.Values) Answer {
	n, ok := whole(q.Get("n"))
	if !ok {
		return Fail(422, "bad_number", "n: ціле число від 0 до 999999999999")
	}
	f := [3]string{q.Get("one"), q.Get("few"), q.Get("many")}
	for _, w := range f {
		if w = strings.TrimSpace(w); w == "" || utf8.RuneCountInString(w) > 60 {
			return Fail(422, "bad_forms", "Потрібні три форми слова до 60 символів: one=товар, few=товари, many=товарів")
		}
	}
	form := numbers.Form(n, f[0], f[1], f[2])
	return Answer{200, map[string]string{"form": form, "text": strconv.FormatInt(n, 10) + " " + form}}
}

func number(q url.Values) Answer {
	n, ok := whole(q.Get("n"))
	if !ok {
		return Fail(422, "bad_number", "n: ціле число від 0 до 999999999999")
	}
	g, ok := map[string]numbers.Gender{"": numbers.Masculine, "m": numbers.Masculine, "f": numbers.Feminine, "n": numbers.Neuter}[q.Get("gender")]
	if !ok {
		return Fail(422, "bad_gender", "gender: m, f або n")
	}
	return Answer{200, map[string]string{"text": numbers.Words(n, g)}}
}
