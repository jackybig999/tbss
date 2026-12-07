package engine

import (
	"fmt"
	"sort"
)

// 事件×岁考证。
//
// 条文库里存在“事件块”：条文号 = 块基数 K + 10×岁（超 13000 减 12000），每个岁数一条。
// 例：K=9971 的 4–70 岁全是“父母双亡”。这是从 age_info 反推出来的库内算术结构，
// 在各块覆盖区间内年龄标签吻合 88%–100%（随机水平约 1.6%），回归测试见 cmd/server/event_chain_test.go。
//
// 用途：已知某件事发生的岁数（考证用），查它在库里对应的条文。
// 这里只做“事实 → 条文”的查表，不预测哪一岁会发生什么；块之外的岁数没有验证，不给号。
// K=11757、K=531 两块内容混杂（吻合 66%、48%），不收录。

// EventBlock 一个已验证的事件块。Lo、Hi 是实测覆盖的岁数区间。
type EventBlock struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	K     int    `json:"k"`
	Lo    int    `json:"lo"`
	Hi    int    `json:"hi"`
}

var eventBlocks = []EventBlock{
	{"parents-die", "父母双亡", 9971, 4, 70},
	{"father-die", "父死之年", 11991, 1, 70}, // 1–8 岁无岁标签，库文写“二岁父亡”等，书表（第五章）同号
	{"mother-die", "母死之年", 60, 1, 60},    // 1–9 岁同上，书第六章把 12070 等写成 1207（缺末位 0）
	{"father-die-son", "父亡生子", 9609, 16, 60},
	{"mother-die-son", "母亡生子", 10059, 16, 60},
	{"husband-die", "夫死之年", 479, 13, 52},
	{"wife-die", "妻死之年", 531, 19, 46}, // 书第十二章“木屯卦（丧原配妻之岁）”12721 起；此前因区间取宽（混入 10–18、47–60 岁）而误判为混杂
	{"concubine-son", "妾氏生子", 11359, 24, 64},
	{"twins", "一胎二子", 9560, 21, 60},
	{"fame", "功名类", 11604, 16, 67},
}

// EventBlocks 返回已验证事件块的副本（按键排序）。
func EventBlocks() []EventBlock {
	out := make([]EventBlock, len(eventBlocks))
	copy(out, eventBlocks)
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// EventAgeResult 一次查询的结果。
type EventAgeResult struct {
	Block    EventBlock       `json:"block"`
	Age      int              `json:"age"`
	Number   int              `json:"number"`
	AgeCheck string           `json:"age_check"`
	Article  *ArticleLiteView `json:"article,omitempty"`
}

// EventAgeNo 事件块在某岁的条文号。
func EventAgeNo(k, age int) int {
	n := k + 10*age
	for n > 13000 {
		n -= 12000
	}
	for n < 1001 {
		n += 12000
	}
	return n
}

// EventAgeLookup 按事件键与岁数查条文。未知事件、区间外的岁数返回错误，不给未验证的号。
func EventAgeLookup(key string, age int) (*EventAgeResult, error) {
	for _, b := range eventBlocks {
		if b.Key != key {
			continue
		}
		if age < b.Lo || age > b.Hi {
			return nil, fmt.Errorf("“%s”块只验证了 %d–%d 岁，%d 岁没有依据", b.Label, b.Lo, b.Hi, age)
		}
		no := EventAgeNo(b.K, age)
		return &EventAgeResult{
			Block: b, Age: age, Number: no,
			AgeCheck: AgeTagCheck(no, age), Article: ArticleLite(no),
		}, nil
	}
	return nil, fmt.Errorf("未知事件：%q", key)
}
