package names

import (
	"errors"
	"strings"
	"testing"
)

func TestPeople(t *testing.T) {
	for full, want := range map[string]string{
		"Коваленко Марія Іванівна":  "Коваленко Марія Іванівна|Коваленко Марії Іванівни|Коваленко Марії Іванівні|Коваленко Марію Іванівну|Коваленко Марією Іванівною|Коваленко Марії Іванівні|Коваленко Маріє Іванівно",
		"Олександр Петрович Шевчук": "Шевчук Олександр Петрович|Шевчука Олександра Петровича|Шевчуку Олександру Петровичу|Шевчука Олександра Петровича|Шевчуком Олександром Петровичем|Шевчуку Олександру Петровичу|Шевчуку Олександре Петровичу",
		"Ілля Швець":                "Швець Ілля|Швеця Іллі|Швецю Іллі|Швеця Іллю|Швецем Іллею|Швецю Іллі|Швецю Ілле",
		"Кравець Сидір":             "Кравець Сидір|Кравця Сидора|Кравцю Сидору|Кравця Сидора|Кравцем Сидором|Кравцю Сидору|Кравцю Сидоре",
		"Ольга Заярна":              "Заярна Ольга|Заярної Ольги|Заярній Ользі|Заярну Ольгу|Заярною Ольгою|Заярній Ользі|Заярна Ольго",
		"Іван Нечуй-Левицький":      "Нечуй-Левицький Іван|Нечуя-Левицького Івана|Нечую-Левицькому Івану|Нечуя-Левицького Івана|Нечуєм-Левицьким Іваном|Нечую-Левицькому Івану|Нечую-Левицький Іване",
		"ДАР'Я ШУЛЬГА":              "ШУЛЬГА ДАР'Я|ШУЛЬГИ ДАР'Ї|ШУЛЬЗІ ДАР'Ї|ШУЛЬГУ ДАР'Ю|ШУЛЬГОЮ ДАР'ЄЮ|ШУЛЬЗІ ДАР'Ї|ШУЛЬГО ДАР'Є",
	} {
		p, err := Parse(full, Unknown)
		if err != nil {
			t.Errorf("%s: %v", full, err)
			continue
		}
		if d := p.Decline(); strings.Join(d.Cases[:], "|") != want {
			t.Errorf("%s:\n got %s\nwant %s", full, strings.Join(d.Cases[:], "|"), want)
		}
	}
}

func TestGreetings(t *testing.T) {
	for full, want := range map[string]string{
		"Олександр": "Шановний Олександре", "Марія Іванівна": "Шановна Маріє Іванівно", "Коваль Ігор": "Шановний Ігорю",
		"Наталія": "Шановна Наталіє", "Любов Косач": "Шановна Любове", "Микола Гоголь": "Шановний Миколо", "Юрій": "Шановний Юрію",
		"Олег Ткачук": "Шановний Олегу", "Тиміш": "Шановний Тимоше", "Ковальська": "Шановна пані Ковальська", "Яків": "Шановний Якове",
		"Лев": "Шановний Леве", "Катя": "Шановна Катю", "Маркович Андрій": "Шановний Андрію", "Андрій Маркович": "Шановний Андрію Марковичу",
	} {
		p, err := Parse(full, Unknown)
		if got := p.Decline().Greeting; err != nil || got != want {
			t.Errorf("%s: %q, %v, want %q", full, got, err, want)
		}
	}
}

func TestItDoesNotGuessWhatNobodyKnows(t *testing.T) {
	for full, want := range map[string]error{
		"Саша Коваленко": ErrGender, "Шевчук": ErrGender, "": ErrEmpty, "John Smith": ErrLetters, "Іван1": ErrLetters,
		"а б в г д": ErrLetters, strings.Repeat("Іван", 40): ErrLong, "<b>Іван</b>": ErrLetters, "-": ErrLetters, "Іван-": ErrLetters,
	} {
		if _, err := Parse(full, Unknown); !errors.Is(err, want) {
			t.Errorf("%q: %v, want %v", full, err, want)
		}
	}
	if p, err := Parse("Саша Коваленко", Male); err != nil || p.Decline().Cases[Genitive] != "Коваленка Саші" {
		t.Error(p.Decline().Cases, err)
	}
}

func FuzzNothingBreaksIt(f *testing.F) {
	for _, s := range []string{"Марія", "Аль-Німр", "я", "Ь ь", "’а", "Швець Ґґ"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		for _, g := range []Gender{Male, Female, Unknown} {
			if p, err := Parse(s, g); err == nil {
				for _, w := range p.Decline().Cases {
					if w == "" || strings.ContainsRune(w, 0) {
						t.Fatalf("%q: %q", s, w)
					}
				}
			}
		}
	})
}
