package engine

import "sync"

// 值年卦分支（倪海夏路数）的扩展点。设计、缺口与验收办法见 docs/ZHINIAN_GUA_BRANCH.md。
//
// 当前没有任何实现：值年卦用的是六十四卦各自的批注表（先天/后天/值年三份），
// 这些表和逐年推进规则没有可靠来源，不能凭口诀或转述实现。
// 将来建库时，实现 ZhiNianProvider 并在 init() 中 RegisterZhiNianProvider 即可，
// 不需要改动现有的坤集、十四表、皇极、视频法链路。

// ZhiNianProvider 值年卦规则库的实现方。
type ZhiNianProvider interface {
	// Name 规则库名称（用于页面标注，如“倪海夏·天纪”）。
	Name() string
	// YearGua 返回某人在某岁的值年卦（上卦、下卦）。ok=false 表示该规则库在此输入下不给卦。
	YearGua(sz SiZhu, gender string, age int) (upper, lower string, ok bool)
}

var (
	zhiNianMu        sync.RWMutex
	zhiNianProviders []ZhiNianProvider
)

// RegisterZhiNianProvider 注册一个规则库实现。nil 被忽略。
func RegisterZhiNianProvider(p ZhiNianProvider) {
	if p == nil {
		return
	}
	zhiNianMu.Lock()
	defer zhiNianMu.Unlock()
	zhiNianProviders = append(zhiNianProviders, p)
}

// ZhiNianStatus 值年卦分支的当前状态，供接口与页面如实展示。
type ZhiNianStatus struct {
	Implemented bool     `json:"implemented"`
	Providers   []string `json:"providers"`
	Note        string   `json:"note"`
	Doc         string   `json:"doc"`
}

// ZhiNianBranchStatus 没有已注册的实现时，如实说明规则库未建立，不输出任何卦或断语。
func ZhiNianBranchStatus() ZhiNianStatus {
	zhiNianMu.RLock()
	defer zhiNianMu.RUnlock()
	st := ZhiNianStatus{Providers: []string{}, Doc: "docs/ZHINIAN_GUA_BRANCH.md"}
	for _, p := range zhiNianProviders {
		st.Providers = append(st.Providers, p.Name())
	}
	st.Implemented = len(st.Providers) > 0
	if st.Implemented {
		st.Note = "已注册值年卦规则库"
	} else {
		st.Note = "值年卦（倪海夏路数）规则库未建立：需要六十四卦先天/后天/值年批注表与逐年推进规则，目前没有可靠来源。"
	}
	return st
}
