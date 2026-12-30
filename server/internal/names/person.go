package names

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

var (
	ErrEmpty   = errors.New("напишіть ім’я")
	ErrLetters = errors.New("ім’я має бути українськими літерами, від одного до чотирьох слів")
	ErrLong    = errors.New("ім’я задовге: до 100 символів")
	ErrGender  = errors.New("не видно, чоловік це чи жінка: додайте gender=m або gender=f")
)

// Person is a name taken apart. Any part may be empty.
type Person struct {
	Family     string
	Given      string
	Patronymic string
	Gender     Gender
}

var word = regexp.MustCompile(`^[А-ЩЬЮЯЄІЇҐа-щьюяєіїґ][А-ЩЬЮЯЄІЇҐа-щьюяєіїґ'’ʼ` + "`" + `]*(-[А-ЩЬЮЯЄІЇҐа-щьюяєіїґ'’ʼ` + "`" + `]+)*$`)

func isPatronymic(w string) bool {
	return ends(strings.ToLower(w), "ович", "евич", "євич", "йович", "івна", "ївна", "лліч", "кузьмич", "лукич", "хомич", "савич", "лінічна")
}

// Parse takes apart «Коваленко Марія Іванівна», «Марія Коваленко», «Марія Іванівна».
func Parse(full string, g Gender) (Person, error) {
	if utf8.RuneCountInString(full) > 100 {
		return Person{}, ErrLong
	}
	w := strings.Fields(full)
	if len(w) == 0 {
		return Person{}, ErrEmpty
	}
	for _, x := range w {
		if !word.MatchString(x) {
			return Person{}, ErrLetters
		}
	}
	var p Person
	// The patronymic says where everything else is. A surname may look like it (Маркович),
	// so the first word is one only if nothing better is found.
	at := -1
	for i := len(w) - 1; i > 0; i-- {
		if isPatronymic(w[i]) && !(i == len(w)-1 && len(w) == 2 && !known(w[0])) {
			at = i
			break
		}
	}
	switch {
	case len(w) == 1:
		if known(w[0]) || !familyLike(w[0]) {
			p.Given = w[0]
		} else {
			p.Family = w[0]
		}
	case len(w) == 2 && at == 1:
		p.Given, p.Patronymic = w[0], w[1]
	case len(w) == 2:
		p.Given, p.Family = w[0], w[1]
		if !known(w[0]) && (known(w[1]) || familyLike(w[0]) && !familyLike(w[1])) {
			p.Given, p.Family = w[1], w[0]
		}
	case len(w) == 3 && at == 2:
		p.Family, p.Given, p.Patronymic = w[0], w[1], w[2]
	case len(w) == 3 && at == 1:
		p.Given, p.Patronymic, p.Family = w[0], w[1], w[2]
	default:
		return Person{}, ErrLetters
	}
	p.Gender = g
	if g == Unknown {
		p.Gender = p.guess()
	}
	if p.Gender == Unknown {
		return p, ErrGender
	}
	return p, nil
}

func familyLike(w string) bool {
	w = strings.ToLower(w)
	return ends(w, "енко", "ук", "юк", "чак", "ський", "ська", "цький", "цька", "зький", "зька", "ов", "ова", "ев", "ева", "єв", "єва", "ін", "іна", "ишин", "ець", "ко", "ик", "ович", "евич", "ак", "як", "ий", "ло", "ар", "ун", "ач") && !known(w)
}

// guess is honest: if nothing tells a man from a woman, it does not guess.
func (p Person) guess() Gender {
	if w := strings.ToLower(p.Patronymic); w != "" {
		if ends(w, "на") {
			return Female
		}
		return Male
	}
	if w := strings.ToLower(p.Given); w != "" {
		switch {
		case slices.Contains(both, w):
		case slices.Contains(men, w):
			return Male
		case slices.Contains(women, w), ends(w, "а", "я"):
			return Female
		default:
			return Male
		}
	}
	switch w := strings.ToLower(p.Family); {
	case ends(w, "ська", "цька", "зька", "ова", "ева", "єва"):
		return Female
	case ends(w, "ський", "цький", "зький", "ов", "ев", "єв", "ий", "ін"):
		return Male
	}
	return Unknown
}

func known(w string) bool {
	w = strings.ToLower(strings.NewReplacer("'", "’", "ʼ", "’", "`", "’").Replace(w))
	return slices.Contains(men, w) || slices.Contains(women, w) || slices.Contains(both, w)
}

type Declined struct {
	Person
	Cases    Forms  // the whole name, in the order it was written: family, given, patronymic
	Greeting string // Шановна Маріє Іванівно
}

func (p Person) Decline() Declined {
	d := Declined{Person: p}
	var given, middle Forms
	add := func(f Forms) {
		for i := range f {
			if d.Cases[i] != "" {
				d.Cases[i] += " "
			}
			d.Cases[i] += f[i]
		}
	}
	if p.Family != "" {
		add(Word(p.Family, Family, p.Gender))
	}
	if p.Given != "" {
		given = Word(p.Given, Given, p.Gender)
		add(given)
	}
	if p.Patronymic != "" {
		middle = Word(p.Patronymic, Patronymic, p.Gender)
		add(middle)
	}
	d.Greeting = "Шановний"
	if p.Gender == Female {
		d.Greeting = "Шановна"
	}
	switch {
	case p.Given != "":
		d.Greeting += strings.TrimRight(" "+given[Vocative]+" "+middle[Vocative], " ")
	case p.Gender == Female:
		d.Greeting += " пані " + d.Cases[Vocative]
	default:
		d.Greeting += " пане " + d.Cases[Vocative]
	}
	return d
}
