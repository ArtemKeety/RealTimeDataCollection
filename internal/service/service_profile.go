package service

import (
	"EnergyProject/internal/model"
	"EnergyProject/internal/repo"
	sh "EnergyProject/internal/schemes"
	session "EnergyProject/internal/session_storage"
	"context"
	"errors"
	"fmt"
	"os"
	"time"
)

type ProfileService struct {
	repo     *repo.Repository
	sessions *session.Storage
	txMgr    *repo.TransactionManager
}

func NewProfileService(repo *repo.Repository, sessions *session.Storage, txMgr *repo.TransactionManager) *ProfileService {
	return &ProfileService{
		repo:     repo,
		sessions: sessions,
		txMgr:    txMgr,
	}
}

func (s *ProfileService) Create(ctx context.Context, input *sh.CreateProfile) (*model.Profile, error) {
	result, err := s.txMgr.WithResult(ctx, func(ctx context.Context, repo *repo.Repository) (*model.Profile, error) {
		if findProfile, _ := repo.Profile.Exist(ctx, input); findProfile != nil {
			return nil, fmt.Errorf("Profile with login '%s' or email '%s' already exists", input.Login, input.Email)
		}
		hash_password, err := hashPassword(input.Password)
		if err != nil {
			return nil, err
		}
		input.Password = hash_password
		user, err := repo.Profile.Create(ctx, input)
		if err != nil {
			return nil, err
		}
		return user, nil
	})

	return result, err
}

func (s *ProfileService) Get(ctx context.Context, id int64) (*model.Profile, error) {
	user, err := s.repo.Profile.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (ProfileService) CreateTokens(user *model.Profile) (*sh.AnswerTokens, error) {
	accessTime, err := time.ParseDuration(os.Getenv("ACCESS_TOKEN_TIME"))
	if err != nil {
		return nil, err
	}

	accessTokens, err := generateToken(user, accessTime, AccessToken)
	if err != nil {
		return nil, err
	}

	refreshTime, err := time.ParseDuration(os.Getenv("REFRESH_TOKEN_TIME"))
	if err != nil {
		return nil, err
	}

	refreshTokens, err := generateToken(user, refreshTime, RefreshToken)
	if err != nil {
		return nil, err
	}

	tokens := &sh.AnswerTokens{
		Tokens: sh.Tokens{
			AccessToken:  accessTokens,
			RefreshToken: refreshTokens,
		},
		ID: user.ID,
	}

	return tokens, nil
}

func (s *ProfileService) Exist(ctx context.Context, input *sh.CreateProfile) (*model.Profile, error) {
	user, err := s.repo.Profile.Exist(ctx, input)
	if err != nil {
		return nil, err
	}
	if !checkPasswordHash(input.Password, user.PasswordHash) {
		return nil, fmt.Errorf("Incorrect password")
	}
	return user, nil
}

func (ProfileService) UpdateTokens(t *sh.Tokens) (*model.Profile, error) {
	_, err := ParseToken(t.AccessToken)
	if err != nil && !errors.Is(err, ErrTokenExpired) {
		return nil, ErrTokenInvalid
	}

	user, err := ParseToken(t.RefreshToken)
	if err != nil {
		return nil, ErrTokenInvalid
	}

	return user, nil
}

func (s *ProfileService) GetAll(ctx context.Context, cursor *sh.Cursor) ([]model.Profile, error) {
	profiles, err := s.repo.Profile.GetAll(ctx, cursor)
	if err != nil {
		return nil, err
	}
	return profiles, nil
}
