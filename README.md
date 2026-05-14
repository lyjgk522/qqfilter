# qqfilter

中文聊天文本中识别经过**混淆**的 QQ 群号，用于游戏/社区风控、反诈骗场景。

## 功能简介

游戏聊天中，诈骗玩家常用各种手段混淆群号，本库可自动识别并标记风险等级：

| 混淆类型 | 示例 |
|---|---|
| 中文小写数字 | `七二八一一五九二六` |
| 中文大写数字 | `7贰8115926` |
| 全角数字 | `７２８１１５９２６` |
| emoji 表盘 | `7️⃣2️⃣8️⃣1️⃣1️⃣5️⃣9️⃣2️⃣6️⃣` |
| 拼音 | `7er8115926` |
| 形近字母 | `72O11592G` |
| 噪音字符 | `72811士大夫59  2···6` |
| 零宽字符 | `7​2​8115926`（含 `\u200b`） |
| 中间夹中文 | `群号728115哈哈926你来不来` |

## 安装

```bash
go get github.com/lyjgk522/qqfilter
```

## 快速开始

```go
package main

import (
    "fmt"
    "github.com/lyjgk522/qqfilter"
)

func main() {
    m := qqfilter.NewMatcher([]string{"728115926"})
    opt := qqfilter.DefaultExtractOptions()

    text := "群号728115哈哈926你来不来"
    for _, ga := range m.Analyze(text, opt) {
        fmt.Printf("level=%s hit=%s digits=%s\n", ga.Level, ga.Hit, ga.Group.Digits)
    }
    // level=BLOCK hit=728115926 digits=728115926
}
```

## 设计思路

```
原始文本
  ↓ stripInvisible()    去除零宽字符 / BOM
  ↓ preReplaceMulti()   替换多字符模式（emoji / 拼音）
  ↓ toDigit()           逐字符映射（中文数字、全角、形近字母…）
  ↓ ExtractGroups()     按 MaxGap 分组，过滤长度
  ↓ Analyze()           黑名单匹配 → 风险分级
```

两阶段处理：**归一化 → 分组 → 黑名单匹配 / 风险分级**

## 关键参数

| 参数 | 默认值 | 说明 |
|---|---|---|
| `MaxGap` | 3 | 两个数字之间允许的最大连续噪音字符数，超过则切断为不同组 |
| `MinLength` | 5 | 数字组最小长度，低于此值忽略（避免误伤"买了 123 个苹果"） |
| `MaxLength` | 11 | 数字组最大长度，0 表示不限（QQ 群号最长 11 位） |

## 风险等级

| 等级 | 说明 |
|---|---|
| `SAFE` | 无可疑数字组 |
| `REVIEW` | 长度符合群号范围（5–11 位），建议人工审核 |
| `BLOCK` | 命中黑名单，建议直接拦截 |

## API 概览

```go
// 创建匹配器，传入已知黑名单群号
m := qqfilter.NewMatcher([]string{"728115926"})

// 动态增删黑名单
m.AddBlack("123456789")
m.RemoveBlack("728115926")

// 简单匹配（归一化 + 黑名单命中 + 关键词 + 评分）
result := m.Match(text)
// result.Hits      命中的群号列表
// result.Score     风险评分
// result.Keywords  命中的关键词

// 分组分析（提取所有数字组并逐一标记风险等级）
opt := qqfilter.DefaultExtractOptions()
analyses := m.Analyze(text, opt)
for _, ga := range analyses {
    // ga.Group.Digits  归一化后的数字串
    // ga.Level         风险等级（SAFE / REVIEW / BLOCK）
    // ga.Hit           命中的黑名单群号
    // ga.Note          说明
}

// 仅提取数字组（不做黑名单匹配）
groups := qqfilter.ExtractGroups(text, opt)

// 仅归一化（返回纯数字串）
norm := qqfilter.Normalize(text)
```

## 运行示例

```bash
go run ./cmd/demo
```

## 运行测试

```bash
go test ./...
```

## 扩展建议

- **大量黑名单**：使用 [Aho-Corasick](https://github.com/cloudflare/ahocorasick) 多模式串匹配，性能更优
- **图片群号**：接入 OCR（Tesseract / 腾讯云），输出文本后复用 `Normalize`
- **热更新黑名单**：定时从 DB/Redis 拉取，结合 `sync.RWMutex` 无锁更新
- **谐音误伤**：形近字母（`O=0`、`l=1`）在正常文本中可能误判，可通过配置开关关闭
- **分布式审计**：将 `MatchResult` 推送到 Kafka，下游做风控统计

## License

[MIT](LICENSE) © 2026 lyjgk522
