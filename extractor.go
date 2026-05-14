package qqfilter

import "strings"

// DigitGroup 一段连续（容忍少量噪音）的数字片段
type DigitGroup struct {
	Digits   string
	RawSpan  string
	Start    int
	End      int
	Length   int
	NoiseCnt int
}

// ExtractOptions 提取参数
type ExtractOptions struct {
	MaxGap    int // 数字之间允许的最大连续噪音字符数
	MinLength int // 输出最小长度
	MaxLength int // 输出最大长度，0 不限
}

func DefaultExtractOptions() ExtractOptions {
	return ExtractOptions{MaxGap: 3, MinLength: 5, MaxLength: 11}
}

// ExtractGroups 从文本中提取所有"数字组"
func ExtractGroups(text string, opt ExtractOptions) []DigitGroup {
	text = stripInvisible(text)
	text = preReplaceMulti(text)

	runes := []rune(text)
	var groups []DigitGroup

	var (
		curDigits strings.Builder
		curStart  = -1
		curEnd    = -1
		curNoise  = 0
		gap       = 0
	)

	flush := func() {
		if curDigits.Len() == 0 {
			curStart, curEnd, curNoise, gap = -1, -1, 0, 0
			return
		}
		d := curDigits.String()
		length := len(d)
		pass := length >= opt.MinLength
		if opt.MaxLength > 0 && length > opt.MaxLength {
			pass = false
		}
		if pass {
			groups = append(groups, DigitGroup{
				Digits:   d,
				RawSpan:  string(runes[curStart:curEnd]),
				Start:    curStart,
				End:      curEnd,
				Length:   length,
				NoiseCnt: curNoise,
			})
		}
		curDigits.Reset()
		curStart, curEnd, curNoise, gap = -1, -1, 0, 0
	}

	for i, r := range runes {
		if v, ok := toDigit(r); ok {
			if curStart == -1 {
				curStart = i
			}
			curDigits.WriteString(v)
			curEnd = i + 1
			curNoise += gap
			gap = 0
			continue
		}
		if curStart == -1 {
			continue
		}
		gap++
		if gap > opt.MaxGap {
			flush()
		}
	}
	flush()
	return groups
}
