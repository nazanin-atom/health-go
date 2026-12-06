package mobile_test

import (
	"testing"

	"app/support/mobile"
)

func TestIsValid(t *testing.T) {
	tests := []struct {
		name   string
		mobile string
		want   bool
	}{
		{name: "local format", mobile: "09123456789", want: true},
		{name: "international format", mobile: "+989123456789", want: true},
		{name: "Persian digits", mobile: "۰۹۱۲۳۴۵۶۷۸۹", want: true},
		{name: "Arabic-Indic digits", mobile: "٠٩١٢٣٤٥٦٧٨٩", want: true},
		{name: "common separators", mobile: "+98 (912) 345-6789", want: true},
		{name: "wrong prefix", mobile: "02123456789"},
		{name: "too short", mobile: "0912345678"},
		{name: "non-digit content", mobile: "09123456abc"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := mobile.IsValid(test.mobile); got != test.want {
				t.Errorf("IsValid(%q) = %t, want %t", test.mobile, got, test.want)
			}
		})
	}
}

func TestNormalize(t *testing.T) {
	got := mobile.Normalize(" +۹۸ (۹۱۲) ۳۴۵-۶۷۸۹ ")
	if got != "09123456789" {
		t.Errorf("Normalize() = %q, want %q", got, "09123456789")
	}
}
