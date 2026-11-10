package backgroundtask

import (
	"context"
	"log"
	"os"
	"sync"
	"time"
	"uuid"
)

type BackgroundWorker struct {
	id       string
	interval time.Duration
}

func NewBackgroundWorker() *BackgroundWorker {
	timeTask, err := time.ParseDuration(os.Getenv("WORKER_TIME"))
	if err != nil {
		panic(err.Error())
	}
	return &BackgroundWorker{
		id:       uuid.NewV4().String(),
		interval: timeTask,
	}
}

func (t *BackgroundWorker) Run(ctx context.Context, wg *sync.WaitGroup, job func(ctx context.Context, ID string)) {
	defer wg.Done()
	log.Printf("worker '%s' start", t.id)
	defer log.Printf("worker '%s' the end", t.id)
	ticker := time.NewTicker(t.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			job(ctx, t.id)
		}
	}
}
