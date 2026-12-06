package api

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"
)

var (
	ErrTaskGroupStopped = errors.New("background task group is stopping")
	ErrTaskLimitReached = errors.New("background task concurrency limit reached")
)

const (
	maxBackgroundTasks    = 64
	backgroundTaskTimeout = 5 * time.Second
)

type backgroundTaskGroup struct {
	mu       sync.Mutex
	ctx      context.Context
	cancel   context.CancelFunc
	idle     chan struct{}
	active   int
	maxTasks int
	stopping bool
}

func newBackgroundTaskGroup(maxTasks int) *backgroundTaskGroup {
	if maxTasks <= 0 {
		maxTasks = maxBackgroundTasks
	}
	ctx, cancel := context.WithCancel(context.Background())
	idle := make(chan struct{})
	close(idle)
	return &backgroundTaskGroup{ctx: ctx, cancel: cancel, idle: idle, maxTasks: maxTasks}
}

func (g *backgroundTaskGroup) Submit(fn func(context.Context)) error {
	g.mu.Lock()
	if g.stopping {
		g.mu.Unlock()
		return ErrTaskGroupStopped
	}
	if g.active >= g.maxTasks {
		g.mu.Unlock()
		return ErrTaskLimitReached
	}
	if g.active == 0 {
		g.idle = make(chan struct{})
	}
	g.active++
	g.mu.Unlock()

	go func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Printf("[PANIC RECOVER] 异步后台任务异常: %v", recovered)
			}
			g.mu.Lock()
			g.active--
			if g.active == 0 {
				close(g.idle)
			}
			g.mu.Unlock()
		}()
		ctx, cancel := context.WithTimeout(g.ctx, backgroundTaskTimeout)
		defer cancel()
		fn(ctx)
	}()
	return nil
}

func (g *backgroundTaskGroup) Wait(ctx context.Context) error {
	g.mu.Lock()
	idle := g.idle
	g.mu.Unlock()
	select {
	case <-idle:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (g *backgroundTaskGroup) Shutdown(ctx context.Context) error {
	g.mu.Lock()
	g.stopping = true
	g.cancel()
	g.mu.Unlock()
	return g.Wait(ctx)
}

var backgroundTasks = newBackgroundTaskGroup(maxBackgroundTasks)

// SafeGo starts a cancellable background task while respecting the process-wide concurrency bound.
func SafeGo(fn func(context.Context)) error {
	return backgroundTasks.Submit(fn)
}

func WaitBackgroundTasks(ctx context.Context) error {
	return backgroundTasks.Wait(ctx)
}

func ShutdownBackgroundTasks(ctx context.Context) error {
	return backgroundTasks.Shutdown(ctx)
}
