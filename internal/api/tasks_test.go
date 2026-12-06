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

func TestBackgroundTaskGroupWaitTimeoutAndRetry(t *testing.T) {
	group := newBackgroundTaskGroup(1)
	release := make(chan struct{})
	if err := group.Submit(func(context.Context) { <-release }); err != nil {
		t.Fatalf("提交后台任务失败: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	if err := group.Wait(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("等待应按上下文超时，得到 %v", err)
	}
	close(release)
	waitCtx, waitCancel := context.WithTimeout(context.Background(), time.Second)
	defer waitCancel()
	if err := group.Wait(waitCtx); err != nil {
		t.Fatalf("任务结束后等待失败: %v", err)
	}
}
