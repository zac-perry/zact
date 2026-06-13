package main

import "testing"

func TestToRoman(t *testing.T) {
	cases := map[int]string{
		1:    "I",
		4:    "IV",
		9:    "IX",
		14:   "XIV",
		49:   "XLIX",
		99:   "XCIX",
		444:  "CDXLIV",
		1994: "MCMXCIV",
		3999: "MMMCMXCIX",
	}

	for input, want := range cases {
		if got := toRoman(input); got != want {
			t.Errorf("toRoman(%d) = %q, want %q", input, got, want)
		}
	}
}

func TestToRomanOutOfRange(t *testing.T) {
	cases := map[int]string{
		0:    "0",
		-5:   "-5",
		4000: "4000",
	}

	for input, want := range cases {
		if got := toRoman(input); got != want {
			t.Errorf("toRoman(%d) = %q, want %q", input, got, want)
		}
	}
}

func TestIsImageFile(t *testing.T) {
	cases := map[string]bool{
		"photo.jpg":   true,
		"photo.JPEG":  true,
		"photo.png":   true,
		"photo.gif":   true,
		"photo.webp":  true,
		"document.md": false,
		"style.css":   false,
		"no-ext":      false,
	}

	for path, want := range cases {
		if got := isImageFile(path); got != want {
			t.Errorf("isImageFile(%q) = %v, want %v", path, got, want)
		}
	}
}
