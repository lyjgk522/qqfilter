package qqfilter

import "testing"

func TestNormalize(t *testing.T) {
	cases := map[string]string{
		"7二8115926":            "728115926",
		"7贰8115926":            "728115926",
		"７２８１１５９２６":            "728115926",
		"七二八一一五九二六":           "728115926",
		"7\u200b2\u200b8115926": "728115926",
	}
	for in, want := range cases {
		if got := Normalize(in); got != want {
			t.Errorf("Normalize(%q)=%q want %q", in, got, want)
		}
	}
}
