package backgroundtask

import (
	"EnergyProject/internal/service"
	"context"
	"log"
	"os"
	"time"
)

type MeasurementValueTask struct {
	service   *service.Service
	opTimeout time.Duration
}

func NewMeasurementValueTask(s *service.Service) *MeasurementValueTask {
	opTimeout, err := time.ParseDuration(os.Getenv("TIMEOUT"))
	if err != nil {
		panic(err.Error())
	}
	return &MeasurementValueTask{
		service:   s,
		opTimeout: opTimeout,
	}

}

func (t *MeasurementValueTask) Insert(ctx context.Context, ID string) {
	localCtx, cancel := context.WithTimeout(ctx, t.opTimeout)
	defer cancel()
	err := t.service.MeasurementValue.ProcessBatch(localCtx)
	if err != nil {
		log.Printf("Error in task(%s) - %v", ID, err)
	}
}
