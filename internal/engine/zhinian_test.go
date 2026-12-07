package engine

import "testing"

type fakeZhiNian struct{}

func (fakeZhiNian) Name() string { return "测试库" }
func (fakeZhiNian) YearGua(SiZhu, string, int) (string, string, bool) {
	return "乾", "乾", true
}

// 没有注册任何实现时必须如实说明“未建立”；注册后状态随之变化；nil 被忽略。
func TestZhiNianBranchStatus(t *testing.T) {
	st := ZhiNianBranchStatus()
	if st.Implemented || len(st.Providers) != 0 || st.Note == "" || st.Doc == "" {
		t.Fatalf("未注册时应为未实现且有说明: %+v", st)
	}
	RegisterZhiNianProvider(nil)
	if ZhiNianBranchStatus().Implemented {
		t.Fatal("注册 nil 不应改变状态")
	}
	zhiNianMu.Lock()
	saved := zhiNianProviders
	zhiNianMu.Unlock()
	defer func() {
		zhiNianMu.Lock()
		zhiNianProviders = saved
		zhiNianMu.Unlock()
	}()
	RegisterZhiNianProvider(fakeZhiNian{})
	st = ZhiNianBranchStatus()
	if !st.Implemented || len(st.Providers) != 1 || st.Providers[0] != "测试库" {
		t.Errorf("注册后状态不对: %+v", st)
	}
}
