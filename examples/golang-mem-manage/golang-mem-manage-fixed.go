package main

import (
	"context"
	"fmt"
	"runtime"
	"sync"
)

const (
	totalIterations = 1_000_000
	chunkSize       = 1024
	maxCacheBytes   = 1024 * 1024 // Limite fixo de 1 MB para evitar crescimento ilimitado (CWE-401/CWE-770)
	workerCount     = 4           // Pool fixo de goroutines para limitar concorrência
)

// boundedCache mantém apenas os bytes mais recentes até maxSize,
// evitando alocação e retenção ilimitadas em memória.
type boundedCache struct {
	mu      sync.Mutex
	buf     []byte
	maxSize int
}

func newBoundedCache(maxSize int) *boundedCache {
	return &boundedCache{
		buf:     make([]byte, 0, maxSize),
		maxSize: maxSize,
	}
}

func (c *boundedCache) Append(data []byte) {
	if c.maxSize <= 0 || len(data) == 0 {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if len(data) >= c.maxSize {
		c.buf = c.buf[:0]
		c.buf = append(c.buf, data[len(data)-c.maxSize:]...)
		return
	}

	overflow := len(c.buf) + len(data) - c.maxSize
	if overflow > 0 {
		copy(c.buf, c.buf[overflow:])
		c.buf = c.buf[:len(c.buf)-overflow]
	}
	c.buf = append(c.buf, data...)
}

func startWorkerPool(ctx context.Context, workers int, jobs <-chan []byte, wg *sync.WaitGroup) {
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case d, ok := <-jobs:
					if !ok {
						return
					}
					_ = len(d) // Simula processamento sem reter referência após concluir
				}
			}
		}()
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cache := newBoundedCache(maxCacheBytes)
	jobs := make(chan []byte, workerCount*2)

	var wg sync.WaitGroup
	startWorkerPool(ctx, workerCount, jobs, &wg)

	for i := 0; i < totalIterations; i++ {
		data := make([]byte, chunkSize)
		cache.Append(data)

		select {
		case jobs <- data:
		case <-ctx.Done():
		}

		if i%100_000 == 0 {
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			fmt.Printf("Iteração %d — Alocado: %d MB | Goroutines: %d\n", i, m.Alloc/1024/1024, runtime.NumGoroutine())
		}
	}

	close(jobs)
	wg.Wait()
	runtime.GC()

	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("Finalizado — Alocado: %d MB | Goroutines: %d\n", m.Alloc/1024/1024, runtime.NumGoroutine())
}
