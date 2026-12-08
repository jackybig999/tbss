package engine

import (
	"fmt"
	"strings"
	"testing"
)

// 起卦过程说明（后台步骤三原样显示）必须与引擎实际取数一致：
// 加数之和等于和；说明里的余数就是 DanYu / ShuangYu；余 0 时写“取十位数”；最终卦名与 DanGua / ShuangGua 一致。
func TestQiGuaRuleMatchesNumbers(t *testing.T) {
	zero, five := 0, 0
	sum := func(a []int) (s int) {
		for _, x := range a {
			s += x
		}
		return
	}
	for y := 1901; y <= 2030; y++ {
		for _, g := range []string{"男", "女"} {
			r := CalculateFull(y, (y%12)+1, (y%28)+1, (y*7)%24, 15, g)
			gi := r.GuaInfo
			if sum(gi.DanNums) != gi.DanSum || sum(gi.ShuangNums) != gi.ShuangSum {
				t.Fatalf("%d %s: 加数之和与和不符 %v=%d %v=%d", y, g, gi.DanNums, gi.DanSum, gi.ShuangNums, gi.ShuangSum)
			}
			for _, c := range []struct {
				rule string
				yu   int
				gua  string
				base int
			}{
				{gi.DanRule, gi.DanYu, gi.DanGua, baseAfter(gi.DanSum, 25)},
				{gi.ShuangRule, gi.ShuangYu, gi.ShuangGua, baseAfter(gi.ShuangSum, 30)},
			} {
				if !strings.Contains(c.rule, fmt.Sprintf("起【%s】", c.gua)) {
					t.Fatalf("%d %s: 说明未写明所起之卦 %q (卦 %s)", y, g, c.rule, c.gua)
				}
				if c.base%10 == 0 {
					zero++
					if !strings.Contains(c.rule, fmt.Sprintf("余 0，取十位数 %d", c.yu)) {
						t.Fatalf("%d %s: 余0 说明不对 %q (yu=%d)", y, g, c.rule, c.yu)
					}
				} else if !strings.Contains(c.rule, fmt.Sprintf("去十取余得 %d", c.yu)) || c.yu != c.base%10 {
					t.Fatalf("%d %s: 余数说明不对 %q (yu=%d base=%d)", y, g, c.rule, c.yu, c.base)
				}
				if c.yu == 5 {
					five++
					if !strings.Contains(c.rule, "寄宫") {
						t.Fatalf("%d %s: 余5 应说明寄宫 %q", y, g, c.rule)
					}
				}
			}
		}
	}
	if zero == 0 || five == 0 {
		t.Fatalf("样本没覆盖到余0（%d）或余5（%d）", zero, five)
	}
	t.Logf("覆盖 余0 %d 次、余5 %d 次", zero, five)
}

func baseAfter(sum, limit int) int {
	if sum > limit {
		return sum - limit
	}
	return sum
}
