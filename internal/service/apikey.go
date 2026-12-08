package service

import (
	"EnergyProject/internal/model"
	"EnergyProject/internal/repo"
	sh "EnergyProject/internal/schemes"
	session "EnergyProject/internal/session_storage"
	"EnergyProject/utils"
	"context"
	"fmt"
	"os"
	"strconv"
	"time"
)

type ApiKeyService struct {
	repo           *repo.Repository
	session        *session.Storage
	txMgr          *repo.TransactionManager
	sessionManager *session.SessionManager
	maxKey         int64
	delCount       int64
	delTime        time.Duration
}

func NewApiKeyService(r *repo.Repository, s *session.Storage, txMgr *repo.TransactionManager) *ApiKeyService {
	maxKey, err := strconv.ParseInt(os.Getenv("MAX_COMPANY"), 10, 64)
	if err != nil {
		panic(err.Error())
	}
	delCount, err := strconv.ParseInt(os.Getenv("DEL_KEY_COUNT"), 10, 64)
	if err != nil {
		panic(err.Error())
	}
	delTime, err := time.ParseDuration(os.Getenv("DEL_KEY_TIME"))
	if err != nil {
		panic(err.Error())
	}
	return &ApiKeyService{
		maxKey:         maxKey,
		repo:           r,
		session:        s,
		txMgr:          txMgr,
		delCount:       delCount,
		delTime:        delTime,
		sessionManager: session.NewSessionManager(s),
	}
}

func (s *ApiKeyService) Create(ctx context.Context, input *sh.CreateApiKey, profileID int64, isAdmin bool) (*sh.AnswerApiKey, error) {
	key, err := utils.GenerateUniqueString(32)
	if err != nil {
		return nil, err
	}
	input.HashKey = utils.SimpleHash(key)

	err = s.txMgr.With(ctx, func(ctx context.Context, repo *repo.Repository) error {
		ok, err := repo.Twin.ProfileHas(ctx, profileID, input.TwinID)
		if err != nil {
			return err
		}
		if !ok && !isAdmin {
			return fmt.Errorf("No access for action")
		}
		if err := repo.Twin.LockByID(ctx, input.TwinID); err != nil {
			return err
		}
		count, err := repo.ApiKey.CountByTwin(ctx, input.TwinID)
		if err != nil {
			return err
		}
		if count >= s.maxKey {
			return fmt.Errorf("limit exceeded, max ApiKey for twin - %d", s.maxKey)
		}
		_, err = repo.ApiKey.Create(ctx, input, profileID)
		if err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	res := &sh.AnswerApiKey{Key: key}
	return res, nil
}

func (s *ApiKeyService) Valid(ctx context.Context, key string) (int64, error) {
	hashKey := utils.SimpleHash(key)
	twinID, err := s.repo.ApiKey.FindTwinIDByHashKey(ctx, hashKey)
	if err != nil {
		return twinID, err
	}
	return twinID, nil
}

func (s *ApiKeyService) GetAll(ctx context.Context, profileID int64, isAdmin bool, cursor *sh.Cursor) (keys []model.ApiKey, err error) {
	if isAdmin {
		keys, err = s.repo.ApiKey.GetAll(ctx, cursor)
	} else {
		keys, err = s.repo.ApiKey.GetAllByProfile(ctx, cursor, profileID)
	}
	if err != nil {
		return nil, err
	}
	return keys, nil
}

func (s *ApiKeyService) Get(ctx context.Context, profileID, ID int64, isAdmin bool) (keys *model.ApiKey, err error) {
	if isAdmin {
		keys, err = s.repo.ApiKey.Get(ctx, ID)
	} else {
		keys, err = s.repo.ApiKey.GetByProfile(ctx, profileID, ID)
	}
	if err != nil {
		return nil, err
	}
	if keys == nil {
		return nil, fmt.Errorf("No found apiKey")
	}
	return keys, nil
}

func (s *ApiKeyService) Delete(ctx context.Context, profileID, ID int64, isAdmin bool) error {
	lockKey := fmt.Sprintf("apiKey:lock:%d", profileID)
	limitKey := fmt.Sprintf("apiKey:limit:%d", profileID)
	if err := s.session.Lock.SetLock(ctx, lockKey); err != nil {
		return err
	}
	defer s.session.Lock.Unlock(ctx, lockKey)
	count, err := s.session.Limit.Get(ctx, limitKey)
	if err != nil {
		return err
	}
	if count >= s.delCount {
		return fmt.Errorf("limit exceeded")
	}
	err = s.txMgr.With(ctx, func(ctx context.Context, repo *repo.Repository) error {
		ok, err := repo.ApiKey.HasAccess(ctx, profileID, ID)
		if err != nil {
			return err
		}
		if !ok && !isAdmin {
			return fmt.Errorf("No access for action")
		}
		if err := repo.ApiKey.Delete(ctx, ID); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return err
	}
	if err := s.session.Limit.Inc(ctx, limitKey, s.delTime); err != nil {
		return err
	}
	return nil
}
