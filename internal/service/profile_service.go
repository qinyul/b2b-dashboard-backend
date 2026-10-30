package service

import (
	"context"
	"strings"

	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/internal/domain"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/pkg/logger"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/pkg/validator"
)

type profileService struct {
	repo domain.ProfileRepository
}

func NewProfileService(repo domain.ProfileRepository) domain.ProfileService {
	return &profileService{repo: repo}
}

func (s *profileService) GetProfile(ctx context.Context, userID string) (*domain.Profile, error) {
	log := logger.FromContext(ctx)
	log.Info("Fetching profile details", "user_id", userID)

	profile, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return profile, nil
}

func (s *profileService) UpdateProfile(ctx context.Context, userID string, profile *domain.Profile) error {
	log := logger.FromContext(ctx)

	// 1. Sanitize Data
	profile.FullName = strings.TrimSpace(profile.FullName)
	profile.CompanyName = strings.TrimSpace(profile.CompanyName)
	profile.AvatarURL = strings.TrimSpace(profile.AvatarURL)

	// 2. Validate Data
	if err := validator.ValidateStruct(profile); err != nil {
		log.Error("Profile validation failed", "error", err.Error())
		return err
	}

	log.Info("Updating profile details", "user_id", userID)

	// 3. Persist Changes
	if err := s.repo.Update(ctx, userID, profile); err != nil {
		return err
	}

	log.Info("Profile successfully updated", "user_id", userID)
	return nil
}
