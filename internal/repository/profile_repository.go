package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/internal/domain"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/pkg/db"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/pkg/logger"
)

type profileRepository struct{}

func NewProfileRepository() domain.ProfileRepository {
	return &profileRepository{}
}

func (r *profileRepository) GetByID(ctx context.Context, userID string) (*domain.Profile, error) {
	log := logger.FromContext(ctx)
	pool := db.GetPool()

	query := `
		SELECT id, full_name, COALESCE(company_name, ''), COALESCE(avatar_url, ''), updated_at 
		FROM public.profiles 
		WHERE id = $1
	`

	var p domain.Profile
	err := pool.QueryRow(ctx, query, userID).Scan(
		&p.ID,
		&p.FullName,
		&p.CompanyName,
		&p.AvatarURL,
		&p.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			log.Warn("Profile not found", "user_id", userID)
			return nil, errors.New("profile not found")
		}
		log.Error("Database error fetching profile", "error", err.Error())
		return nil, err
	}

	return &p, nil
}

func (r *profileRepository) Update(ctx context.Context, userID string, profile *domain.Profile) error {
	log := logger.FromContext(ctx)
	pool := db.GetPool()

	query := `
		UPDATE public.profiles 
		SET full_name = $1, 
		    company_name = $2, 
		    avatar_url = $3, 
		    updated_at = NOW() 
		WHERE id = $4
	`

	cmdTag, err := pool.Exec(ctx, query, profile.FullName, profile.CompanyName, profile.AvatarURL, userID)
	if err != nil {
		log.Error("Database error updating profile", "error", err.Error())
		return err
	}

	if cmdTag.RowsAffected() == 0 {
		return errors.New("profile not found or no changes made")
	}

	return nil
}
