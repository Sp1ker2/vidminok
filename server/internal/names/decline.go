// Package names declines Ukrainian names by the rules of the 2019 spelling.
// There is no dictionary behind it: only rules, and short lists of what does not obey them.
package names

import (
	"slices"
	"strings"
	"unicode"
)

type Case int

const (
	Nominative Case = iota
	Genitive
	Dative
	Accusative
	Instrumental
	Locative
	Vocative
	cases
)

type Gender string

const (
	Male    Gender = "m"
	Female  Gender = "f"
	Unknown Gender = ""
)

type Kind int

const (
	Given Kind = iota
	Patronymic
	Family
)

// Forms are the seven cases, in the order of the constants.
type Forms [cases]string

const vowels = "аеєиіїоуюя"

func isVowel(r rune) bool { return strings.ContainsRune(vowels, r) }

func ends(w string, all ...string) bool {
	return slices.ContainsFunc(all, func(s string) bool { return strings.HasSuffix(w, s) })
}

// cut takes n letters off the end.
func cut(w string, n int) string {
	r := []rune(w)
	return string(r[:max(0, len(r)-n)])
}

func last(w string, n int) rune { // the n-th letter from the end, beginning with 1
	r := []rune(w)
	if len(r) < n {
		return 0
	}
	return r[len(r)-n]
}

// stem and endings in the order genitive, dative, accusative, instrumental, locative, vocative.
func make7(word, stem string, e [6]string) Forms {
	f := Forms{Nominative: word}
	for i, end := range e {
		f[i+1] = stem + end
	}
	return f
}

func same(word string) (f Forms) {
	for i := range f {
		f[i] = word
	}
	return f
}

// Decline gives all cases of one word written in small letters.
func decline(w string, kind Kind, g Gender) Forms {
	if len([]rune(w)) < 3 && isVowel(last(w, 1)) && w != "ія" || ends(w, "а") && isVowel(last(w, 2)) {
		return same(w) // Ма, Леруа
	}
	if g == Female {
		return female(w, kind)
	}
	return male(w, kind)
}

func female(w string, kind Kind) Forms {
	if kind == Family {
		switch {
		case softAdjective(w):
			return make7(w, cut(w, 1), [6]string{"ьої", "ій", "ю", "ьою", "ій", "я"})
		case adjective(w):
			return make7(w, cut(w, 1), [6]string{"ої", "ій", "у", "ою", "ій", "а"})
		case !ends(w, "а", "я"):
			return same(w) // Коваленко, Шевчук, Мельник
		}
	}
	switch {
	case ends(w, "а", "я"):
		return first(w, kind)
	case ends(w, "ь"): // Нінель, Адель
		s := cut(w, 1)
		return Forms{w, s + "і", s + "і", w, instrumentalOf(w), s + "і", s + "е"}
	case w == "любов":
		return Forms{w, w + "і", w + "і", w, instrumentalOf(w), w + "і", w + "е"}
	}
	return same(w)
}

// instrumentalOf is the third declension: Нінеллю, Любов’ю.
func instrumentalOf(w string) string {
	s := strings.TrimSuffix(w, "ь")
	l := last(s, 1)
	switch {
	case strings.ContainsRune("бпвмфр", l):
		return s + "’ю"
	case isVowel(last(s, 2)):
		return s + string(l) + "ю"
	}
	return s + "ю"
}

// first is the first declension: Марія, Ольга, Микола, Ілля, Шульга.
func first(w string, kind Kind) Forms {
	s, l := cut(w, 1), last(w, 2)
	if ends(w, "я") {
		if l == 'а' && kind == Given { // Рая, Мая
			return make7(w, s, [6]string{"ї", "ї", "ю", "єю", "ї", "ю"})
		}
		if isVowel(l) || strings.ContainsRune("’ьй", l) { // Марія, Мар’я
			return make7(w, s, [6]string{"ї", "ї", "ю", "єю", "ї", "є"})
		}
		voc := "е"
		if kind == Given && w != "ілля" && !strings.ContainsRune("цр", l) {
			voc = "ю" // Галю, Катю, but Ілле, Милице
		}
		return make7(w, s, [6]string{"і", "і", "ю", "ею", "і", voc})
	}
	if strings.ContainsRune("жчшщ", l) {
		voc := "о"
		if kind == Given && strings.ContainsRune("чщ", l) {
			voc = "е"
		}
		return make7(w, s, [6]string{"і", "і", "у", "ею", "і", voc})
	}
	return make7(w, s, [6]string{"и", soften(s) + "\x00", "у", "ою", soften(s) + "\x00", "о"}).fix()
}

// fix is for endings that carry their own stem: they are marked with a zero.
func (f Forms) fix() Forms {
	for i, w := range f {
		if whole, ok := strings.CutSuffix(w, "\x00"); ok {
			r := []rune(whole)
			f[i] = string(r[len([]rune(f[Nominative]))-1:])
		}
	}
	return f
}

// soften is what happens before і: Ольга, Ользі; Шевчуха, Шевчусі.
func soften(s string) string {
	b := cut(s, 1)
	switch last(s, 1) {
	case 'г', 'ґ':
		return b + "зі"
	case 'к':
		return b + "ці"
	case 'х':
		return b + "сі"
	}
	return s + "і"
}

func adjective(w string) bool {
	if slices.Contains(adjectives, w) {
		return true
	}
	if slices.Contains(nouns, w) || len([]rune(w)) < 5 {
		return false
	}
	if ends(w, "ова", "ева", "єва", "іна", "їна", "шина", "ська", "цька", "зька") {
		return true
	}
	return ends(w, "на", "енька") // Заярна, Гречана, Нікітина
}

func softAdjective(w string) bool {
	return ends(w, "жня", "рхня", "ородня", "ротня", "рішня")
} // Задорожня

func male(w string, kind Kind) Forms {
	l := last(w, 1)
	switch {
	case kind == Patronymic:
		return make7(w, w, [6]string{"а", "у", "а", "ем", "у", "у"})
	case ends(w, "а", "я"):
		return first(w, kind)
	case kind == Family && ends(w, "ий"):
		s := cut(w, 2)
		if ends(w, "лиций") {
			return make7(w, s, [6]string{"ього", "ьому", "ього", "им", "ьому", "ий"})
		}
		return make7(w, s, [6]string{"ого", "ому", "ого", "им", "ому", "ий"})
	case kind == Family && ends(w, "жній", "рхній", "одній", "отній", "ірній", "райній", "ішній"):
		return make7(w, cut(w, 2), [6]string{"ього", "ьому", "ього", "ім", "ьому", "ій"})
	case ends(w, "ой") && kind == Family && len([]rune(w)) > 4:
		return make7(w, cut(w, 2), [6]string{"ого", "ому", "ого", "им", "ому", "ой"})
	case l == 'й':
		s := cut(w, 1)
		return make7(w, s, [6]string{"я", "ю", "я", "єм", "ю", "ю"})
	case kind == Family && ends(w, "их") && len([]rune(w)) > 4:
		return same(w) // Черних
	case l == 'о':
		if isVowel(last(w, 2)) {
			return same(w) // Маріо
		}
		if ends(w, "ьо") { // Федьо
			return soft(w, cut(w, 2))
		}
		if kind == Given && !ends(w, "ко", "ило", "йло", "вло", "тро", "карпо") || kind == Family && !ends(w, "ко", "ло", "хно", "гно", "иво", "ихо") || ends(w, "елло", "еко", "ско") && !ends(w, "дзеско") {
			return same(w) // Пабло, Леонардо, Франсиско
		}
		return hard(w, cut(w, 1), kind)
	case isVowel(l):
		return same(w) // Гете, Нечипоренкі do not exist in singular
	case l == 'ь':
		return soft(w, stemOf(w, kind))
	case strings.ContainsRune("жчшщ", l):
		voc := "у"
		if l == 'ж' || w == "тиміш" || w == "тимош" {
			voc = "е"
		}
		return make7(w, stemOf(w, kind), [6]string{"а", "у", "а", "ем", "у", voc})
	case l == 'р' && slices.Contains(softR, w):
		return soft(w, w)
	case l == 'р' && slices.Contains(mixedR, w):
		return make7(w, w, [6]string{"а", "у", "а", "ом", "у", "у"})
	case kind == Family && ends(w, "ов", "ев", "єв", "ів", "їв", "ін", "їн", "ин") && len([]rune(w)) > 4 && !slices.Contains(plainN, w):
		return make7(w, w, [6]string{"а", "у", "а", "им", "у", "е"})
	}
	return hard(w, stemOf(w, kind), kind)
}

func soft(w, s string) Forms {
	return make7(w, s, [6]string{"я", "ю", "я", "ем", "ю", "ю"})
}

func hard(w, s string, kind Kind) Forms {
	f := make7(w, s, [6]string{"а", "у", "а", "ом", "у", "е"})
	switch l := last(s, 1); {
	case strings.ContainsRune("гґкх", l):
		f[Vocative] = s + "у"
	case strings.ContainsRune("жчшщ", l):
		f[Instrumental], f[Vocative] = s+"ем", s+"е"
	}
	return f
}

// stemOf takes away or changes the vowel that lives only in the nominative:
// Кравець, Кравця; Сидір, Сидора; Кривоніс, Кривоноса.
func stemOf(w string, kind Kind) string {
	if s, ok := stems[w]; ok && kind == Given || ok && ends(w, "ець", "ень", "іль") {
		return s
	}
	if kind == Family {
		for end, s := range familyStems {
			if head, ok := strings.CutSuffix(w, end); ok && (head == "" || ends(head, "о", "и")) {
				return head + s
			}
		}
	}
	bare := strings.TrimSuffix(w, "ь")
	head, l := cut(bare, 2), last(bare, 3)
	switch {
	case !hasVowel(head) && !(ends(w, "єць") && head != ""): // Швець, Блок
	case ends(w, "єць"):
		return head + "йц"
	case ends(w, "лець"):
		return head + "ьц"
	case ends(w, "ець"):
		return head + "ц"
	case ends(w, "чок", "шок", "жок", "нок", "док", "бок", "ьок") && kind == Family, ends(w, "ьок"):
		return head + "к"
	case ends(w, "ок") && l == 'т' && kind == Family:
		return head + "к"
	}
	return bare
}

func hasVowel(w string) bool { return strings.ContainsAny(w, vowels) }

// Word declines a word and keeps how it was written: МАРІЯ, Марія, O’Коннор.
func Word(w string, kind Kind, g Gender) Forms {
	parts := strings.Split(w, "-")
	var out Forms
	for i, p := range parts {
		low := strings.ToLower(strings.NewReplacer("'", "’", "ʼ", "’", "`", "’").Replace(p))
		f := decline(low, kind, g)
		if i+1 < len(parts) && (slices.Contains(articles, low) || slices.Contains(titles, strings.ToLower(parts[i+1]))) {
			f = same(low) // Аль-Німр, Якуб-ага
		}
		for c := range f {
			if i > 0 {
				out[c] += "-"
			}
			out[c] += dress(f[c], p)
		}
	}
	return out
}

// dress puts capital letters and the apostrophe back as they were.
func dress(w, like string) string {
	r, l := []rune(w), []rune(like)
	all := len(l) > 1
	for _, c := range l {
		all = all && !unicode.IsLower(c)
	}
	for i := range r {
		if all || i < len(l) && unicode.IsUpper(l[i]) {
			r[i] = unicode.ToUpper(r[i])
		}
	}
	w = string(r)
	for _, a := range []string{"'", "ʼ", "`"} {
		if strings.Contains(like, a) {
			return strings.ReplaceAll(w, "’", a)
		}
	}
	return w
}
