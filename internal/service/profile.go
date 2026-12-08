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

type ProfileService struct {
	repo           *repo.Repository
	sessions       *session.Storage
	txMgr          *repo.TransactionManager
	accessTime     time.Duration
	refreshTime    time.Duration
	secret         string
	refreshLimit   int64
	sessionManager *session.SessionManager
}

func NewProfileService(repo *repo.Repository, s *session.Storage, txMgr *repo.TransactionManager) *ProfileService {
	accessTime, err := time.ParseDuration(os.Getenv("ACCESS_TOKEN_TIME"))
	if err != nil {
		panic("read from env")
	}
	refreshTime, err := time.ParseDuration(os.Getenv("REFRESH_TOKEN_TIME"))
	if err != nil {
		panic("read from env")
	}
	refreshLimit, err := strconv.ParseInt(os.Getenv("REFRESH_LIMIT"), 10, 64)
	if err != nil {
		panic("read from env")
	}
	return &ProfileService{
		repo:           repo,
		sessions:       s,
		txMgr:          txMgr,
		accessTime:     accessTime,
		refreshTime:    refreshTime,
		secret:         os.Getenv("SECRET_KEY"),
		refreshLimit:   refreshLimit,
		sessionManager: session.NewSessionManager(s),
	}
}

func (s *ProfileService) Registry(ctx context.Context, input *sh.CreateProfile) (*sh.AnswerTokens, error) {
	profile, err := s.txMgr.WithResult(ctx, func(ctx context.Context, repo *repo.Repository) (*model.Profile, error) {
		user, err := repo.Profile.Exists(ctx, input)
		if err != nil {
			return nil, err
		}
		if user != nil {
			return nil, fmt.Errorf("Profile with login '%s' or email '%s' already exists", input.Login, input.Email)
		}
		hash_password, err := utils.GetHashPassword(input.Password)
		if err != nil {
			return nil, err
		}
		input.Password = hash_password
		profile, err := repo.Profile.Create(ctx, input)
		if err != nil {
			return nil, err
		}
		return profile, nil
	})
	if err != nil {
		return nil, err
	}
	accessToken, err := utils.GenerateToken(profile, s.accessTime, s.secret)
	if err != nil {
		return nil, err
	}
	refreshToken, err := utils.GenerateUniqueString(32)
	if err != nil {
		return nil, err
	}
	if err := s.sessions.Auth.CreateSession(ctx, refreshToken, profile, s.refreshTime); err != nil {
		return nil, err
	}
	tokens := &sh.AnswerTokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ID:           profile.ID,
	}
	return tokens, err
}

func (s *ProfileService) Get(ctx context.Context, id int64) (*model.Profile, error) {
	user, err := s.repo.Profile.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *ProfileService) Login(ctx context.Context, input *sh.CreateProfile) (*sh.AnswerTokens, error) {
	user, err := s.repo.Profile.Exists(ctx, input)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, fmt.Errorf("Profile not found")
	}
	if !utils.CheckHash(input.Password, user.PasswordHash) {
		return nil, fmt.Errorf("Incorrect password")
	}
	accessToken, err := utils.GenerateToken(user, s.accessTime, s.secret)
	if err != nil {
		return nil, err
	}
	refreshToken, err := utils.GenerateUniqueString(32)
	if err != nil {
		return nil, err
	}
	if err := s.sessions.Auth.CreateSession(ctx, refreshToken, user, s.refreshTime); err != nil {
		return nil, err
	}
	tokens := &sh.AnswerTokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ID:           user.ID,
	}
	return tokens, err
}

func (s *ProfileService) Refresh(ctx context.Context, t *sh.Tokens) (*sh.AnswerTokens, error) {
	id, err := s.sessions.Auth.Check(ctx, t.RefreshToken)
	if err != nil {
		return nil, err
	}
	lockKey := fmt.Sprintf("lock-key:%d", id)
	if err := s.sessions.Lock.SetLock(ctx, lockKey); err != nil {
		return nil, err
	}
	defer s.sessions.Lock.Unlock(ctx, lockKey)
	limitKey := fmt.Sprintf("limit-key:%d", id)
	countRequest, err := s.sessions.Limit.Get(ctx, limitKey)
	if err != nil {
		return nil, err
	}
	if countRequest >= s.refreshLimit {
		return nil, fmt.Errorf("Refresh limit exceeded")
	}
	profile, err := s.repo.Profile.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, fmt.Errorf("Profile not found")
	}
	accessToken, err := utils.GenerateToken(profile, s.accessTime, s.secret)
	if err != nil {
		return nil, err
	}
	refreshToken, err := utils.GenerateUniqueString(32)
	if err != nil {
		return nil, err
	}
	if err := s.sessions.Auth.CreateSession(ctx, refreshToken, profile, s.refreshTime); err != nil {
		return nil, err
	}
	tokens := &sh.AnswerTokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ID:           profile.ID,
	}
	if err := s.sessions.Auth.Del(ctx, t.RefreshToken); err != nil {
		return nil, err
	}
	if err := s.sessions.Limit.Inc(ctx, limitKey, 1*time.Minute); err != nil {
		return nil, err
	}
	return tokens, nil
}

func (s *ProfileService) GetAll(ctx context.Context, cursor *sh.Cursor) ([]model.Profile, error) {
	profiles, err := s.repo.Profile.GetAll(ctx, cursor)
	if err != nil {
		return nil, err
	}
	return profiles, nil
}

func (s *ProfileService) LogOut(ctx context.Context, t *sh.Tokens) error {
	if err := s.sessions.Auth.Del(ctx, t.RefreshToken); err != nil {
		return err
	}
	return nil
}
