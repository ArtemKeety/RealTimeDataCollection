package backgroundtask

import (
	"EnergyProject/internal/service"
	"context"
	"log"
	"os"
	"sync"
	"time"
	"uuid"
)

type BackgroundTask struct {
	service   *service.Service
	id        string
	opTimeout time.Duration
}

func NewBackgroundTask(s *service.Service) *BackgroundTask {
	timeTask, err := time.ParseDuration(os.Getenv("TIMEOUT"))
	if err != nil {
		panic(err.Error())
	}
	return &BackgroundTask{
		service:   s,
		id:        uuid.NewV4().String(),
		opTimeout: timeTask,
	}
}

func (t *BackgroundTask) MeasurementWorker(ctx context.Context, wg *sync.WaitGroup, d time.Duration) {
	defer wg.Done()
	log.Printf("task 'MeasurementEnqueuer' start work, %s", t.id)
	defer log.Printf("task 'MeasurementEnqueuer' the end, %s", t.id)
	ticker := time.NewTicker(d)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			func() {
				localCtx, cancel := context.WithTimeout(ctx, t.opTimeout)
				defer cancel()
				err := t.service.MeasurementValue.ProcessBatch(localCtx)
				if err != nil {
					log.Printf("Error in task(%s) - %v", t.id, err)
				}
			}()
		}
	}
}
