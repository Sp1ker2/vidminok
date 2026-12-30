// Package numbers writes numbers and sums of money in Ukrainian words.
package numbers

import (
	"errors"
	"fmt"
	"strings"
)

const Most = 999_999_999_999

var (
	ErrAmount   = errors.New("сума має бути числом від 0 до 999999999999.99, копійок не більш як дві цифри")
	ErrCurrency = errors.New("валюта: UAH, USD або EUR")
)

// Form picks the word for a number: 1 товар, 2 товари, 5 товарів.
func Form(n int64, one, few, many string) string {
	if n < 0 {
		n = -n
	}
	switch d := n % 10; {
	case n%100 >= 11 && n%100 <= 14:
		return many
	case d == 1:
		return one
	case d >= 2 && d <= 4:
		return few
	}
	return many
}

type Gender int

const (
	Masculine Gender = iota
	Feminine
	Neuter
)

var (
	ones = [3][3]string{{"", "один", "два"}, {"", "одна", "дві"}, {"", "одне", "два"}}
	low  = []string{"", "", "", "три", "чотири", "п’ять", "шість", "сім", "вісім", "дев’ять", "десять", "одинадцять", "дванадцять", "тринадцять",
		"чотирнадцять", "п’ятнадцять", "шістнадцять", "сімнадцять", "вісімнадцять", "дев’ятнадцять"}
	tens     = []string{"", "", "двадцять", "тридцять", "сорок", "п’ятдесят", "шістдесят", "сімдесят", "вісімдесят", "дев’яносто"}
	hundreds = []string{"", "сто", "двісті", "триста", "чотириста", "п’ятсот", "шістсот", "сімсот", "вісімсот", "дев’ятсот"}
	big      = []struct {
		size           int64
		gender         Gender
		one, few, many string
	}{
		{1_000_000_000, Masculine, "мільярд", "мільярди", "мільярдів"},
		{1_000_000, Masculine, "мільйон", "мільйони", "мільйонів"},
		{1000, Feminine, "тисяча", "тисячі", "тисяч"},
	}
)

func small(n int64, g Gender) (out []string) {
	if h := hundreds[n/100]; h != "" {
		out = append(out, h)
	}
	if n %= 100; n >= 20 {
		out = append(out, tens[n/10])
		n %= 10
	}
	if n > 2 {
		out = append(out, low[n])
	} else if n > 0 {
		out = append(out, ones[g][n])
	}
	return out
}

// Words writes a number from 0 to Most.
func Words(n int64, g Gender) string {
	if n == 0 {
		return "нуль"
	}
	var out []string
	for _, b := range big {
		if k := n / b.size; k > 0 {
			out = append(append(out, small(k, b.gender)...), Form(k, b.one, b.few, b.many))
			n %= b.size
		}
	}
	return strings.Join(append(out, small(n, g)...), " ")
}

type currency struct {
	gender           Gender
	whole, hundredth [3]string
}

var currencies = map[string]currency{
	"UAH": {Feminine, [3]string{"гривня", "гривні", "гривень"}, [3]string{"копійка", "копійки", "копійок"}},
	"USD": {Masculine, [3]string{"долар США", "долари США", "доларів США"}, [3]string{"цент", "центи", "центів"}},
	"EUR": {Neuter, [3]string{"євро", "євро", "євро"}, [3]string{"цент", "центи", "центів"}},
}

// Money writes a sum as documents want it: «одна тисяча гривень 05 копійок».
// The sum comes as text: a floating number would lose kopecks.
func Money(amount, code string) (string, error) {
	c, ok := currencies[code]
	if !ok {
		return "", ErrCurrency
	}
	whole, part, dot := strings.Cut(strings.ReplaceAll(amount, ",", "."), ".")
	w, ok1 := digits(whole, 12)
	p, ok2 := digits(part+strings.Repeat("0", max(0, 2-len(part))), 2)
	if !ok1 || dot && (!ok2 || part == "") {
		return "", ErrAmount
	}
	return fmt.Sprintf("%s %s %02d %s", Words(w, c.gender), Form(w, c.whole[0], c.whole[1], c.whole[2]), p, Form(p, c.hundredth[0], c.hundredth[1], c.hundredth[2])), nil
}

func digits(s string, most int) (n int64, ok bool) {
	if s == "" || len(s) > most {
		return 0, false
	}
	for _, c := range []byte(s) {
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int64(c-'0')
	}
	return n, true
}
