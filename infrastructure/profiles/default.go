package profiles

import (
	"context"
	"errors"

	"github.com/leo2904/forge/domain"
)

type DefaultService struct {
	profile domain.Profile
}

func NewDefaultService() *DefaultService {
	return &DefaultService{
		profile: domain.Profile{Name: "default"},
	}
}

func (s *DefaultService) Resolve(_ context.Context, _ domain.Operation) (domain.Profile, error) {
	if s.profile.Name == "" {
		return domain.Profile{}, errors.New("profile name is required")
	}
	return s.profile, nil
}
