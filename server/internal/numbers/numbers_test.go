package numbers

import "testing"

func TestForm(t *testing.T) {
	for n, want := range map[int64]string{0: "товарів", 1: "товар", 2: "товари", 4: "товари", 5: "товарів", 11: "товарів", 12: "товарів", 14: "товарів", 21: "товар", 22: "товари", 111: "товарів", 121: "товар", 1000: "товарів", -1: "товар"} {
		if got := Form(n, "товар", "товари", "товарів"); got != want {
			t.Errorf("%d %s, want %s", n, got, want)
		}
	}
}

func TestMoney(t *testing.T) {
	for amount, want := range map[string]string{
		"0":               "нуль гривень 00 копійок",
		"1":               "одна гривня 00 копійок",
		"2,5":             "дві гривні 50 копійок",
		"1250.01":         "одна тисяча двісті п’ятдесят гривень 01 копійка",
		"21002.22":        "двадцять одна тисяча дві гривні 22 копійки",
		"1000000":         "один мільйон гривень 00 копійок",
		"2000011000.11":   "два мільярди одинадцять тисяч гривень 11 копійок",
		"999999999999.99": "дев’ятсот дев’яносто дев’ять мільярдів дев’ятсот дев’яносто дев’ять мільйонів дев’ятсот дев’яносто дев’ять тисяч дев’ятсот дев’яносто дев’ять гривень 99 копійок",
	} {
		if got, err := Money(amount, "UAH"); err != nil || got != want {
			t.Errorf("%s: %q, %v", amount, got, err)
		}
	}
	for code, want := range map[string]string{"USD": "два долари США 01 цент", "EUR": "два євро 01 цент"} {
		if got, err := Money("2.01", code); err != nil || got != want {
			t.Errorf("%s: %q, %v", code, got, err)
		}
	}
	for _, bad := range []string{"", ".", "1.", ".5", "-1", "1e3", "1.234", "1000000000000", "1 000", "abc", "1.5.5", "٣"} {
		if got, err := Money(bad, "UAH"); err != ErrAmount {
			t.Errorf("%q: %q, %v", bad, got, err)
		}
	}
	if _, err := Money("1", "RUB"); err != ErrCurrency {
		t.Error(err)
	}
}
