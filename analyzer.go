package qqfilter

import "strings"

type RiskLevel int

const (
	RiskSafe RiskLevel = iota
	RiskReview
	RiskBlock
)

func (r RiskLevel) String() string {
	switch r {
	case RiskSafe:
		return "SAFE"
	case RiskReview:
		return "REVIEW"
	case RiskBlock:
		return "BLOCK"
	}
	return "UNKNOWN"
}

type GroupAnalysis struct {
	Group DigitGroup
	Level RiskLevel
	Hit   string
	Note  string
}

func (m *Matcher) Analyze(text string, opt ExtractOptions) []GroupAnalysis {
	groups := ExtractGroups(text, opt)
	black := m.snapshotBlack()
	var out []GroupAnalysis

	for _, g := range groups {
		ga := GroupAnalysis{Group: g, Level: RiskSafe}

		for b := range black {
			if b != "" && strings.Contains(g.Digits, b) {
				ga.Level = RiskBlock
				ga.Hit = b
				ga.Note = "命中黑名单"
				break
			}
		}

		if ga.Level == RiskSafe {
			switch {
			case g.Length >= 5 && g.Length <= 11 && g.NoiseCnt > 0:
				ga.Level = RiskReview
				ga.Note = "疑似群号（含噪音字符）"
			case g.Length >= 5 && g.Length <= 11:
				ga.Level = RiskReview
				ga.Note = "疑似群号（长度匹配）"
			default:
				ga.Note = "长度不符，忽略"
			}
		}
		out = append(out, ga)
	}
	return out
}
