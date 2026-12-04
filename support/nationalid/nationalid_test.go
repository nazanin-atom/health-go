package nationalid_test

import (
	"testing"

	"app/support/nationalid"
)

func TestIsValid(t *testing.T) {
	tests := []struct {
		name string
		code string
		want bool
	}{
		{name: "valid Latin code", code: "0499370899", want: true},
		{name: "valid code with leading zero", code: "0013542419", want: true},
		{name: "Persian digits", code: "۰۴۹۹۳۷۰۸۹۹", want: true},
		{name: "Arabic-Indic digits", code: "٠٤٩٩٣٧٠٨٩٩", want: true},
		{name: "invalid checksum", code: "0012345678"},
		{name: "repeated digits", code: "0000000000"},
		{name: "wrong length", code: "499370899"},
		{name: "non-digit", code: "04993708x9"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := nationalid.IsValid(test.code); got != test.want {
				t.Errorf("IsValid(%q) = %t, want %t", test.code, got, test.want)
			}
		})
	}
}

func TestNormalize(t *testing.T) {
	got := nationalid.Normalize("  ۰۴۹۹٣٧۰۸۹۹  ")
	if got != "0499370899" {
		t.Errorf("Normalize() = %q, want %q", got, "0499370899")
	}
}
