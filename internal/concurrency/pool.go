package concurrency

import (
	"fmt"
	"ops-sync-hub/internal/utils"
)

type WorkerPool struct {
	taskQueue chan func()
}

func NewWorkerPool(workerCount int) *WorkerPool {
	pool := &WorkerPool{
		taskQueue: make(chan func(), 100), // 队列容量 100
	}

	for i := 0; i < workerCount; i++ {
		go func() {
			// 捕获goroutine中的panic , 不会直接导致程序停掉
			defer func() {
				if r := recover(); r != nil {
					if err, ok := r.(error); ok {
						utils.Logger.Error(err.Error())
					} else {
						utils.Logger.Error(fmt.Sprintf("worker %d panicked: %v", i, r))
					}
				}
			}()
			pool.worker(i)
		}()
	}
	return pool
}

func (p *WorkerPool) worker(id int) {
	for task := range p.taskQueue {
		task()
	}
}

func (p *WorkerPool) Submit(task func()) {
	select {
	case p.taskQueue <- task:
	default:
		fmt.Println("task queue is full, dropping task")
	}
}
