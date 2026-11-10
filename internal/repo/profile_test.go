package repo

import (
	sh "EnergyProject/internal/schemes"
	"context"
	"testing"
	"time"
)

func TestRepositoryCreateProfile(t *testing.T) {
	repo := NewRepositoryTest(t)

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute*1)
	defer cancel()

	scheme := &sh.CreateProfile{
		Login:    "test",
		Email:    "test@test.com",
		Password: "test",
	}
	user, err := repo.Profile.Create(ctx, scheme)
	if err != nil {
		t.Fatalf("Failed to create profile: %v", err)
	}
	if user == nil {
		t.Fatal("Expected user, got nil")
	}
	_, err = repo.Profile.Create(ctx, scheme)
	if err == nil {
		t.Fatalf("Create exist profile: %v", err)
	}
}

func TestRepositoryExistProfile(t *testing.T) {
	repo := NewRepositoryTest(t)

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute*1)
	defer cancel()

	scheme := &sh.CreateProfile{
		Login:    "test",
		Email:    "test@test.com",
		Password: "test",
	}
	ex, err := repo.Profile.Exists(ctx, scheme)
	if err != nil {
		t.Fatalf("Failed to check profile existence: %v", err)
	}
	if ex != nil {
		t.Fatal("Expected nil user, got non-nil")
	}
	user, err := repo.Profile.Create(ctx, scheme)
	if err != nil {
		t.Fatalf("Failed to create profile: %v", err)
	}
	if user == nil {
		t.Fatal("Expected user, got nil")
	}
	ex, err = repo.Profile.Exists(ctx, scheme)
	if err != nil {
		t.Fatalf("Failed to check profile existence: %v", err)
	}
	if ex == nil {
		t.Fatal("Expected user, got nil")
	}

}
