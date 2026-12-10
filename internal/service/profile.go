package service

import (
	"EnergyProject/internal/model"
	"EnergyProject/internal/repo"
	sh "EnergyProject/internal/schemes"
	session "EnergyProject/internal/session_storage"
	"EnergyProject/utils"
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
)

var (
	exists   = errors.New("profile already exists")
	notFound = errors.New("profile not found")
)

type ProfileService struct {
	repo         *repo.Repository
	sessions     *session.Storage
	txMgr        *repo.TransactionManager
	manager      *session.SessionManager
	accessTime   time.Duration
	refreshTime  time.Duration
	secret       string
	refreshLimit int64
}

func NewProfileService(repo *repo.Repository, s *session.Storage, txMgr *repo.TransactionManager, manager *session.SessionManager) *ProfileService {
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
		repo:         repo,
		sessions:     s,
		txMgr:        txMgr,
		accessTime:   accessTime,
		refreshTime:  refreshTime,
		secret:       os.Getenv("SECRET_KEY"),
		refreshLimit: refreshLimit,
		manager:      manager,
	}
}

func (s *ProfileService) Registry(ctx context.Context, input *sh.CreateProfile) (*sh.AnswerTokens, error) {
	profile, err := s.txMgr.WithResult(ctx, func(ctx context.Context, repo *repo.Repository) (*model.Profile, error) {
		user, err := repo.Profile.Exists(ctx, input)
		if err != nil {
			return nil, err
		}
		if user != nil {
			return nil, exists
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
	tokens, err := s.createTokens(profile)
	if err != nil {
		return nil, err
	}
	if err := s.sessions.Auth.CreateSession(ctx, tokens.RefreshToken, profile, s.refreshTime); err != nil {
		return nil, err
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
		return nil, notFound
	}
	if !utils.CheckHash(input.Password, user.PasswordHash) {
		return nil, fmt.Errorf("Incorrect password")
	}
	tokens, err := s.createTokens(user)
	if err != nil {
		return nil, err
	}
	if err := s.sessions.Auth.CreateSession(ctx, tokens.RefreshToken, user, s.refreshTime); err != nil {
		return nil, err
	}
	return tokens, err
}

func (s *ProfileService) Refresh(ctx context.Context, oldTokens *sh.Tokens) (*sh.AnswerTokens, error) {
	id, err := s.sessions.Auth.Check(ctx, oldTokens.RefreshToken)
	if err != nil {
		return nil, err
	}
	profile, err := s.repo.Profile.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, notFound
	}
	tokens, err := s.createTokens(profile)
	if err != nil {
		return nil, err
	}
	ttl := 1 * time.Minute
	key := fmt.Sprintf("profile:%d", id)
	err = s.manager.WithLimit(ctx, s.refreshLimit, key, ttl, func(ctx context.Context) error {
		_, err := s.sessions.Auth.Check(ctx, oldTokens.RefreshToken)
		if err != nil {
			return err
		}
		if err := s.sessions.Auth.CreateSession(ctx, tokens.RefreshToken, profile, s.refreshTime); err != nil {
			return err
		}
		if err := s.sessions.Auth.Del(ctx, oldTokens.RefreshToken); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return tokens, err
}

func (s *ProfileService) GetAll(ctx context.Context, cursor *sh.Cursor) ([]model.Profile, error) {
	profiles, err := s.repo.Profile.GetAll(ctx, cursor)
	if err != nil {
		return nil, err
	}
	return profiles, nil
}

func (s *ProfileService) LogOut(ctx context.Context, oldTokens *sh.Tokens) error {
	if err := s.sessions.Auth.Del(ctx, oldTokens.RefreshToken); err != nil {
		return err
	}
	return nil
}

func (s *ProfileService) createTokens(user *model.Profile) (*sh.AnswerTokens, error) {
	accessToken, err := utils.GenerateToken(user, s.accessTime, s.secret)
	if err != nil {
		return nil, err
	}
	refreshToken, err := utils.GenerateUniqueString(32)
	if err != nil {
		return nil, err
	}
	tokens := &sh.AnswerTokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ID:           user.ID,
	}
	return tokens, err
}
