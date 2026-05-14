package qqfilter

import "testing"

func TestExtractGroupsGap(t *testing.T) {
	opt := ExtractOptions{MaxGap: 3, MinLength: 5, MaxLength: 11}

	gs := ExtractGroups("加我群 7二8 1 15 哈哈哈哈哈哈 9926 好来玩", opt)
	if len(gs) != 1 || gs[0].Digits != "728115" {
		t.Errorf("expect one group 728115, got %#v", gs)
	}

	gs = ExtractGroups("群号728115哈哈926你来不来", opt)
	if len(gs) != 1 || gs[0].Digits != "728115926" {
		t.Errorf("expect 728115926, got %#v", gs)
	}

	gs = ExtractGroups("今天买了123个苹果，又买了456个梨", opt)
	if len(gs) != 0 {
		t.Errorf("expect no group, got %#v", gs)
	}

	gs = ExtractGroups("卡号 1234567890123456 你看", opt)
	if len(gs) != 0 {
		t.Errorf("expect no group (>11), got %#v", gs)
	}
}

func TestAnalyzeRiskLevel(t *testing.T) {
	m := NewMatcher([]string{"728115926"})
	opt := DefaultExtractOptions()

	res := m.Analyze("群号728115哈哈926你来不来", opt)
	if len(res) != 1 || res[0].Level != RiskBlock || res[0].Hit != "728115926" {
		t.Errorf("expect Block on 728115926, got %#v", res)
	}

	res = m.Analyze("我电话13800138000", opt)
	if len(res) != 1 || res[0].Level != RiskReview {
		t.Errorf("expect Review on phone-like number, got %#v", res)
	}
}
