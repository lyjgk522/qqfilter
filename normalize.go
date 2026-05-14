package qqfilter

import (
	"sort"
	"strings"
	"unicode"
)

// digitMap 单字符 → 数字 的映射表（可持续扩充）
var digitMap = map[rune]string{
	// 中文小写
	'零': "0", '一': "1", '二': "2", '两': "2", '三': "3", '四': "4",
	'五': "5", '六': "6", '七': "7", '八': "8", '九': "9",
	// 中文大写（财务）
	'〇': "0", '壹': "1", '贰': "2", '叁': "3", '肆': "4",
	'伍': "5", '陆': "6", '柒': "7", '捌': "8", '玖': "9",
	// 全角数字
	'０': "0", '１': "1", '２': "2", '３': "3", '４': "4",
	'５': "5", '６': "6", '７': "7", '８': "8", '９': "9",
	// 圈码
	'⓪': "0", '①': "1", '②': "2", '③': "3", '④': "4",
	'⑤': "5", '⑥': "6", '⑦': "7", '⑧': "8", '⑨': "9",
	// 形近字母（注意：可能误伤正常文本，可按需关闭）
	'O': "0", 'o': "0", 'I': "1", 'l': "1",
	'Z': "2", 'z': "2", 'S': "5", 'B': "8",
	// 常见谐音字
	'妻': "7", '酒': "9", '久': "9", '刘': "6", '俩': "2", '仨': "3",
}

// multiCharMap 多字符 → 数字（emoji 表盘 / 拼音）
var multiCharMap = map[string]string{
	"0️⃣": "0", "1️⃣": "1", "2️⃣": "2", "3️⃣": "3", "4️⃣": "4",
	"5️⃣": "5", "6️⃣": "6", "7️⃣": "7", "8️⃣": "8", "9️⃣": "9",
	"ling": "0", "yi": "1", "er": "2", "san": "3", "si": "4",
	"wu": "5", "liu": "6", "qi": "7", "ba": "8", "jiu": "9",
}

var multiCharKeys []string

func init() {
	for k := range multiCharMap {
		multiCharKeys = append(multiCharKeys, k)
	}
	sort.Slice(multiCharKeys, func(i, j int) bool {
		return len(multiCharKeys[i]) > len(multiCharKeys[j])
	})
}

func stripInvisible(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch r {
		case '\u200b', '\u200c', '\u200d', '\u200e', '\u200f', '\ufeff':
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func preReplaceMulti(text string) string {
	for _, k := range multiCharKeys {
		if strings.Contains(text, k) {
			text = strings.ReplaceAll(text, k, multiCharMap[k])
		}
	}
	return text
}

// Normalize 把混淆文本归一化为纯数字串，非数字、非映射字符将被丢弃。
func Normalize(text string) string {
	text = stripInvisible(text)
	text = preReplaceMulti(text)

	var b strings.Builder
	b.Grow(len(text))
	for _, r := range text {
		if v, ok := digitMap[r]; ok {
			b.WriteString(v)
			continue
		}
		if unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// toDigit 判断单个 rune 是否能映射为数字。
func toDigit(r rune) (string, bool) {
	if r >= '0' && r <= '9' {
		return string(r), true
	}
	if v, ok := digitMap[r]; ok {
		return v, true
	}
	return "", false
}
