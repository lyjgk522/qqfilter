package qqfilter

import (
	"regexp"
	"strings"
	"sync"
)

type MatchResult struct {
	Raw        string
	Normalized string
	Hits       []string
	Score      int
	Keywords   []string
}

type Matcher struct {
	mu        sync.RWMutex
	blackList map[string]struct{}
	keywords  []string
	digitRe   *regexp.Regexp
}

func NewMatcher(blackList []string) *Matcher {
	m := &Matcher{
		blackList: make(map[string]struct{}, len(blackList)),
		keywords: []string{
			"群", "QQ", "qq", "Q群", "q群",
			"加我", "进群", "扫码", "福利",
			"刷单", "返利", "兼职", "代充",
		},
		digitRe: regexp.MustCompile(`\d{5,12}`),
	}
	for _, b := range blackList {
		m.blackList[b] = struct{}{}
	}
	return m
}

func (m *Matcher) AddBlack(qq ...string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, q := range qq {
		m.blackList[q] = struct{}{}
	}
}

func (m *Matcher) RemoveBlack(qq ...string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, q := range qq {
		delete(m.blackList, q)
	}
}

func (m *Matcher) snapshotBlack() map[string]struct{} {
	m.mu.RLock()
	defer m.mu.RUnlock()
	cp := make(map[string]struct{}, len(m.blackList))
	for k, v := range m.blackList {
		cp[k] = v
	}
	return cp
}

func (m *Matcher) Match(text string) *MatchResult {
	res := &MatchResult{Raw: text}
	res.Normalized = Normalize(text)

	nums := m.digitRe.FindAllString(res.Normalized, -1)
	black := m.snapshotBlack()
	hitSet := make(map[string]struct{})
	for _, n := range nums {
		if _, ok := black[n]; ok {
			hitSet[n] = struct{}{}
			continue
		}
		for b := range black {
			if strings.Contains(n, b) {
				hitSet[b] = struct{}{}
			}
		}
	}
	for h := range hitSet {
		res.Hits = append(res.Hits, h)
	}

	lower := strings.ToLower(text)
	for _, kw := range m.keywords {
		if strings.Contains(lower, strings.ToLower(kw)) {
			res.Keywords = append(res.Keywords, kw)
		}
	}

	res.Score = m.score(res, text)
	return res
}

func (m *Matcher) score(r *MatchResult, raw string) int {
	score := 0
	score += len(r.Hits) * 50
	score += len(r.Keywords) * 10

	noise := 0
	for _, ch := range raw {
		if !('0' <= ch && ch <= '9') &&
			(ch < 'a' || ch > 'z') &&
			(ch < 'A' || ch > 'Z') && ch != ' ' {
			noise++
		}
	}
	if noise >= 3 && len(r.Hits) > 0 {
		score += 20
	}
	return score
}
