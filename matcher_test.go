package qqfilter

import "testing"

func TestMatcherBasic(t *testing.T) {
	m := NewMatcher([]string{"728115926"})

	cases := []struct {
		text   string
		expect bool
	}{
		{"72811士大夫59  2···6", true},
		{"7二8115926", true},
		{"7贰8115926", true},
		{"Q群：７２８１１５９２６", true},
		{"七二八一一五九二六", true},
		{"728-115-926", true},
		{"加我QQ728\u200b115\u200b926一起", true},
		{"今晚一起开黑啊", false},
	}

	for _, c := range cases {
		r := m.Match(c.text)
		got := len(r.Hits) > 0
		if got != c.expect {
			t.Errorf("text=%q hits=%v normalized=%q expect=%v",
				c.text, r.Hits, r.Normalized, c.expect)
		}
	}
}
