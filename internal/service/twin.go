package service

import (
	"EnergyProject/internal/model"
	"EnergyProject/internal/repo"
	sh "EnergyProject/internal/schemes"
	session "EnergyProject/internal/session_storage"
	"context"
	"fmt"
	"os"
	"strconv"
	"time"
)

type TwinService struct {
	repo           *repo.Repository
	session        *session.Storage
	txMgr          *repo.TransactionManager
	sessionManager *session.SessionManager
	maxTwin        int64
	delCount       int64
	delTime        time.Duration
}

func NewTwinService(repo *repo.Repository, s *session.Storage, txMgr *repo.TransactionManager) *TwinService {
	maxTwin, err := strconv.ParseInt(os.Getenv("MAX_TWIN"), 10, 64)
	if err != nil {
		panic(err.Error())
	}
	delCount, err := strconv.ParseInt(os.Getenv("DEL_TWIN_COUNT"), 10, 64)
	if err != nil {
		panic(err.Error())
	}
	delTime, err := time.ParseDuration(os.Getenv("DEL_TWIN_TIME"))
	if err != nil {
		panic(err.Error())
	}
	return &TwinService{
		repo:           repo,
		session:        s,
		txMgr:          txMgr,
		sessionManager: session.NewSessionManager(s),
		maxTwin:        maxTwin,
		delCount:       delCount,
		delTime:        delTime,
	}
}

func (s *TwinService) Create(ctx context.Context, profileID int64, isAdmin bool, input *sh.CreateTwin) (*model.Twin, error) {
	result, err := s.txMgr.WithResult(ctx, func(ctx context.Context, repo *repo.Repository) (*model.Twin, error) {
		ok, err := repo.Company.IsMember(ctx, profileID, input.CompanyID)
		if err != nil {
			return nil, err
		}
		if !ok && !isAdmin {
			return nil, fmt.Errorf("user %d doesn`t have access to company %d", profileID, input.CompanyID)
		}
		if err := repo.Company.LockByID(ctx, input.CompanyID); err != nil {
			return nil, err
		}
		count, err := repo.Twin.CountByCompany(ctx, input.CompanyID)
		if err != nil {
			return nil, err
		}
		if count >= s.maxTwin {
			return nil, fmt.Errorf("limit exceeded, max twin - %d", s.maxTwin)
		}
		twin, err := repo.Twin.Create(ctx, input)
		if err != nil {
			return nil, err
		}
		return twin, nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *TwinService) GetAll(ctx context.Context, isAdmin bool, profileID int64, cursor *sh.Cursor) (twins []model.Twin, err error) {
	if isAdmin {
		twins, err = s.repo.Twin.GetAll(ctx, cursor)
	} else {
		twins, err = s.repo.Twin.GetAllByProfile(ctx, profileID, cursor)
	}
	if err != nil {
		return nil, err
	}
	return twins, nil
}

func (s *TwinService) Get(ctx context.Context, isAdmin bool, profileID, twinID int64) (twin *model.Twin, err error) {
	if isAdmin {
		twin, err = s.repo.Twin.Get(ctx, twinID)
	} else {
		twin, err = s.repo.Twin.GetByProfile(ctx, profileID, twinID)
	}
	if err != nil {
		return nil, err
	}
	if twin == nil {
		return nil, fmt.Errorf("twin %d not found", twinID)
	}
	return twin, nil
}

func (s *TwinService) Delete(ctx context.Context, isAdmin bool, profileID, twinID int64) error {
	lockKey := fmt.Sprintf("twin:lock:%d", profileID)
	limitKey := fmt.Sprintf("twin:limit:%d", profileID)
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
		ok, err := repo.Twin.ProfileHas(ctx, profileID, twinID)
		if err != nil {
			return err
		}
		if !ok && !isAdmin {
			return fmt.Errorf("no access to action")
		}
		if err := repo.Twin.Delete(ctx, twinID); err != nil {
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
