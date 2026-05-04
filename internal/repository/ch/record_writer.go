package ch

import (
	"context"
	"fmt"
	"log"
	"ops-sync-hub/config"
	"ops-sync-hub/internal/repository/model"
	"ops-sync-hub/internal/utils"
	"sync"
	"time"

	"go.uber.org/zap"
)

// AsyncBatchWriter 泛型异步写入器
type AsyncBatchWriter[T any] struct {
	dataCh        chan T
	batchSize     int
	flushInterval time.Duration
	orm           *ClickHouseORM
	tableName     string
	onError       func([]T, error)
	maxRetries    int
	retryDelay    time.Duration

	mu     sync.Mutex
	closed bool
	wg     sync.WaitGroup
}

var AsyncRecordWriter AsyncBatchWriter[model.UniversalRecord]
var AsyncDeviceWriter AsyncBatchWriter[model.DeviceFingerprint]

func InitAsyncBatchWriter() {
	AsyncRecordWriter = *NewAsyncBatchWriter[model.UniversalRecord](
		Orm,
		config.DC.CH.TableUniversalRecord,
		config.DC.CH.BatchSize,
		time.Duration(config.DC.CH.FlushInterval),
		WithErrorHandler[model.UniversalRecord](func(data []model.UniversalRecord, err error) {
			log.Printf("SceneData lost after retries: %v, error: %v", len(data), err)
		}),
		WithMaxRetries[model.UniversalRecord](3),
		WithRetryDelay[model.UniversalRecord](200*time.Millisecond),
	)
	AsyncDeviceWriter = *NewAsyncBatchWriter[model.DeviceFingerprint](
		Orm,
		config.DC.CH.TableDeviceFingerprint,
		config.DC.CH.BatchSize,
		time.Duration(config.DC.CH.FlushInterval),
		WithErrorHandler[model.DeviceFingerprint](func(data []model.DeviceFingerprint, err error) {
			log.Printf("SceneData lost after retries: %v, error: %v", len(data), err)
		}),
		WithMaxRetries[model.DeviceFingerprint](3),
		WithRetryDelay[model.DeviceFingerprint](200*time.Millisecond),
	)
}

type WriterOption[T any] func(*AsyncBatchWriter[T])

func WithErrorHandler[T any](handler func([]T, error)) WriterOption[T] {
	return func(w *AsyncBatchWriter[T]) {
		w.onError = handler
	}
}

func WithMaxRetries[T any](retries int) WriterOption[T] {
	return func(w *AsyncBatchWriter[T]) {
		w.maxRetries = retries
	}
}

func WithRetryDelay[T any](delay time.Duration) WriterOption[T] {
	return func(w *AsyncBatchWriter[T]) {
		w.retryDelay = delay
	}
}

func NewAsyncBatchWriter[T any](
	orm *ClickHouseORM,
	tableName string,
	batchSize int,
	flushInterval time.Duration,
	opts ...WriterOption[T],
) *AsyncBatchWriter[T] {
	w := &AsyncBatchWriter[T]{
		dataCh:        make(chan T, 10000),
		batchSize:     batchSize,
		flushInterval: flushInterval,
		orm:           orm,
		tableName:     tableName,
		maxRetries:    3,
		retryDelay:    200 * time.Millisecond,
	}

	for _, opt := range opts {
		opt(w)
	}

	w.wg.Add(1)
	go w.run()
	return w
}

func (w *AsyncBatchWriter[T]) Write(data T) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return fmt.Errorf("writer is closed")
	}
	w.dataCh <- data
	return nil
}

func (w *AsyncBatchWriter[T]) run() {
	defer w.wg.Done()

	// 使用 Ticker 作为定时器
	ticker := time.NewTicker(w.flushInterval * time.Second)
	defer ticker.Stop()

	batch := make([]T, 0, w.batchSize)

	flush := func() {
		if len(batch) == 0 {
			return
		}
		w.flushWithRetry(batch)
		batch = batch[:0]
	}

	for {
		select {
		case item, ok := <-w.dataCh:
			if !ok {
				// channel closed
				flush()
				return
			}
			batch = append(batch, item)
			if len(batch) >= w.batchSize {
				flush()
			}
		case <-ticker.C:
			flush() // 定时触发
		}
	}
}

func (w *AsyncBatchWriter[T]) flushWithRetry(data []T) {
	var err error
	for i := 0; i <= w.maxRetries; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		err = w.orm.Insert(ctx, w.tableName, data)
		cancel()

		if err == nil {
			utils.Logger.Info("batch flushed",
				zap.Int("count", len(data)),
				zap.String("table", w.tableName),
			)
			return
		}

		utils.Logger.Warn("Flush attempt failed",
			zap.Int("attempt", i+1),
			zap.Int("max_retries", w.maxRetries),
			zap.Error(err),
		)
		if i < w.maxRetries {
			time.Sleep(w.retryDelay * time.Duration(1<<uint(i))) // exponential backoff
		}
	}

	// 最终失败
	if w.onError != nil {
		w.onError(data, err)
	} else {
		utils.Logger.Error("Final flush failed after retries",
			zap.Int("retries", w.maxRetries),
			zap.Error(err),
		)
	}
}

func (w *AsyncBatchWriter[T]) Close() error {
	w.mu.Lock()
	if w.closed {
		w.mu.Unlock()
		return nil
	}
	w.closed = true
	close(w.dataCh)
	w.mu.Unlock()

	w.wg.Wait()
	return nil
}
