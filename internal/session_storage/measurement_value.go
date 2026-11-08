package sessionstorage

import (
	"EnergyProject/internal/model"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"github.com/redis/go-redis/v9"
)

const (
	myList   = "measurement_value"
	saveList = "measurement_value_save"
)

type MeasurementValueStorage struct {
	redis     *redis.Client
	batchSize int64
}

func NewMeasurementValue(r *redis.Client) *MeasurementValueStorage {
	batchSize, err := strconv.ParseInt(os.Getenv("REDIS_BATCH_SIZE"), 10, 64)
	if err != nil {
		panic(err.Error())
	}
	return &MeasurementValueStorage{
		redis:     r,
		batchSize: batchSize,
	}
}

func (r *MeasurementValueStorage) Enqueue(ctx context.Context, value model.MeasurementValue) error {
	v, err := json.Marshal(value)
	if err != nil {
		return err
	}

	err = r.redis.RPush(ctx, myList, v).Err()
	if err != nil {
		return err
	}
	return nil
}

func (r *MeasurementValueStorage) EnqueueBatch(ctx context.Context, values []model.MeasurementValue) error {
	if len(values) == 0 {
		return nil
	}
	v := make([]any, 0, len(values))
	for _, value := range values {
		data, err := json.Marshal(value)
		if err != nil {
			return err
		}
		v = append(v, data)
	}
	err := r.redis.RPush(ctx, myList, v...).Err()
	if err != nil {
		return err
	}
	return nil
}

func (r *MeasurementValueStorage) ClaimBatch(ctx context.Context, key string) ([]model.MeasurementValue, error) {
	rArgs := redis.LMoveMArgs{Count: r.batchSize, Order: redis.LMoveMBulk}
	s := r.redis.LMoveM(ctx, myList, key, "LEFT", "RIGHT", rArgs)
	if err := s.Err(); err != nil {
		return nil, err
	}

	res := s.Val()
	if len(res) == 0 {
		return nil, fmt.Errorf("len values is 0")
	}

	err := r.redis.RPush(ctx, saveList, key).Err()
	if err != nil {
		return nil, err
	}

	values := make([]model.MeasurementValue, len(res))
	for idx, str := range res {
		err := json.Unmarshal([]byte(str), &values[idx])
		if err != nil {
			return nil, err
		}
	}

	return values, nil
}

func (r *MeasurementValueStorage) Ack(ctx context.Context, key string) error {
	pipe := r.redis.TxPipeline()
	pipe.LRem(ctx, saveList, 1, key)
	pipe.Del(ctx, key)
	_, err := pipe.Exec(ctx)
	if err != nil {
		return err
	}
	return nil
}
