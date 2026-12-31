package svc

import "context"

// AllReady 并发探测避免五次超时串行叠加，取消后缓冲区仍能接收其余结果。
func (s *ServiceContext) AllReady(ctx context.Context) bool {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	checks := []func(context.Context) bool{s.CheckIdentity, s.CheckDevice, s.CheckRhythm, s.CheckPlatform, s.CheckIntegration}
	results := make(chan bool, len(checks))
	for _, check := range checks {
		// 每个探测只写入一次，失败时由调用方取消剩余 RPC。
		go func() { results <- check(ctx) }()
	}
	for range checks {
		if !<-results {
			return false
		}
	}
	return true
}
