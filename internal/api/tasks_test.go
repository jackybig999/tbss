package api

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestBackgroundTaskGroupBoundsAndStops(t *testing.T) {
	group := newBackgroundTaskGroup(1)
	started := make(chan struct{})
	if err := group.Submit(func(ctx context.Context) {
		close(started)
		<-ctx.Done()
	}); err != nil {
		t.Fatalf("提交首个后台任务失败: %v", err)
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("后台任务未启动")
	}
	if err := group.Submit(func(context.Context) {}); !errors.Is(err, ErrTaskLimitReached) {
		t.Fatalf("并发上限应拒绝额外任务，得到 %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := group.Shutdown(ctx); err != nil {
		t.Fatalf("取消并等待后台任务失败: %v", err)
	}
	if err := group.Submit(func(context.Context) {}); !errors.Is(err, ErrTaskGroupStopped) {
		t.Fatalf("停机后应拒绝新任务，得到 %v", err)
	}
}
