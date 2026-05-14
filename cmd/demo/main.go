package main

import (
	"fmt"

	"github.com/lyjgk522/qqfilter"
)

func main() {
	m := qqfilter.NewMatcher([]string{"728115926"})

	samples := []string{
		"72811士大夫59  2···6",
		"7er8115926 一起玩",
		"加我Q群7贰8115926有福利",
		"加我群 7二8 1 15 哈哈哈哈哈哈 9926 好来玩",
		"群号728115哈哈926你来不来",
		"今天我买了123个苹果，又买了456个梨",
		"7贰8️⃣1 1 5 9 2 6 来福利群",
		"我电话13800138000",
		"今晚开黑吗",
	}

	opt := qqfilter.DefaultExtractOptions()
	for _, s := range samples {
		fmt.Println("原文:", s)
		res := m.Analyze(s, opt)
		if len(res) == 0 {
			fmt.Println("  (无可疑数字组)")
		}
		for _, ga := range res {
			fmt.Printf("  [%d-%d] digits=%s len=%d noise=%d level=%s hit=%s note=%s span=%q\n",
				ga.Group.Start, ga.Group.End, ga.Group.Digits, ga.Group.Length,
				ga.Group.NoiseCnt, ga.Level, ga.Hit, ga.Note, ga.Group.RawSpan)
		}
		fmt.Println()
	}
}
