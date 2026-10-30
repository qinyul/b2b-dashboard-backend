package domain

import (
	"context"
	"time"
)

type Profile struct {
	ID          string     `json:"id"`
	FullName    string     `json:"full_name" validate:"required,min=2,max=100"`
	CompanyName string     `json:"company_name"`
	AvatarURL   string     `json:"avatar_url"`
	UpdatedAt   *time.Time `json:"updated_at,omitempty"`
}

type ProfileRepository interface {
	GetByID(ctx context.Context, userID string) (*Profile, error)
	Update(ctx context.Context, userID string, profile *Profile) error
}

type ProfileService interface {
	GetProfile(ctx context.Context, userID string) (*Profile, error)
	UpdateProfile(ctx context.Context, userID string, profile *Profile) error
}
