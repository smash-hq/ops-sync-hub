package service

import (
	"ops-sync-hub/internal/concurrency"
	"ops-sync-hub/internal/dto"
)

type TaskService struct {
	pool    *concurrency.WorkerPool
	limiter *concurrency.Limiter
}

var Task *TaskService

func InitTaskService() {
	// 初始化 worker pool 和 limiter
	pool := concurrency.NewWorkerPool(10) // 10 worker
	limiter := concurrency.NewLimiter(5)  // 每秒最多 5 个请求
	Task = &TaskService{pool: pool, limiter: limiter}
}

func (s *TaskService) SubmitTask(data dto.Data) bool {
	if !s.limiter.Allow() {
		return false
	}
	s.pool.Submit(func() {
		DoWork(data)
	})
	return true
}
